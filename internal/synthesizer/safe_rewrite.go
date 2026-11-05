package synthesizer

import (
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
	"github.com/alexandrmotologa/schemaguard/internal/model"
)

// SynthesizeSafeRewrite produces zero-downtime, non-locking migration SQL for a given change.
func SynthesizeSafeRewrite(c *diff.SchemaChange, dialect model.Dialect) string {
	switch c.Action {
	case diff.ActionAlterColType:
		newType := fmt.Sprintf("%v", c.NewValue)
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("-- ZERO-DOWNTIME EXPAND & CONTRACT: %s.%s -> %s\n", c.TableName, c.ColumnName, newType))
		sb.WriteString(fmt.Sprintf("-- Phase 1 (Safe Expand): Add temporary column with target type\n"))
		sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s_v2 %s;\n\n", c.TableName, c.ColumnName, newType))
		sb.WriteString(fmt.Sprintf("-- Phase 2 (Backfill): Run in manageable batches to prevent replication lag\n"))
		sb.WriteString(fmt.Sprintf("-- UPDATE %s SET %s_v2 = %s WHERE %s_v2 IS NULL;\n\n", c.TableName, c.ColumnName, c.ColumnName, c.ColumnName))
		sb.WriteString(fmt.Sprintf("-- Phase 3 (Safe Contract): Drop old column and rename after app deploy switches reads/writes\n"))
		sb.WriteString(fmt.Sprintf("-- ALTER TABLE %s DROP COLUMN %s;\n", c.TableName, c.ColumnName))
		sb.WriteString(fmt.Sprintf("-- ALTER TABLE %s RENAME COLUMN %s_v2 TO %s;", c.TableName, c.ColumnName, c.ColumnName))
		return sb.String()

	case diff.ActionSetNotNull:
		if dialect == model.DialectPostgres {
			chkName := fmt.Sprintf("check_%s_%s_not_null", c.TableName, c.ColumnName)
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("-- ZERO-DOWNTIME NOT NULL: Add check constraint marked NOT VALID without table lock\n"))
			sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s CHECK (%s IS NOT NULL) NOT VALID;\n\n", c.TableName, chkName, c.ColumnName))
			sb.WriteString(fmt.Sprintf("-- Validate constraint concurrently in background\n"))
			sb.WriteString(fmt.Sprintf("ALTER TABLE %s VALIDATE CONSTRAINT %s;", c.TableName, chkName))
			return sb.String()
		}
		return synthesizeForwardStatement(c, dialect)

	case diff.ActionAddColumn:
		if col, ok := c.NewValue.(*model.Column); ok && !col.IsNullable && col.DefaultValue == nil && !col.IsIdentity {
			if dialect == model.DialectPostgres {
				chkName := fmt.Sprintf("check_%s_%s_not_null", c.TableName, c.ColumnName)
				var sb strings.Builder
				sb.WriteString(fmt.Sprintf("-- ZERO-DOWNTIME ADD NOT NULL: Add as nullable first to prevent failure on populated table\n"))
				sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s;\n\n", c.TableName, c.ColumnName, col.DataType))
				sb.WriteString(fmt.Sprintf("-- Backfill rows:\n"))
				sb.WriteString(fmt.Sprintf("-- UPDATE %s SET %s = <default_value> WHERE %s IS NULL;\n\n", c.TableName, c.ColumnName, c.ColumnName))
				sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s CHECK (%s IS NOT NULL) NOT VALID;\n\n", c.TableName, chkName, c.ColumnName))
				sb.WriteString(fmt.Sprintf("ALTER TABLE %s VALIDATE CONSTRAINT %s;", c.TableName, chkName))
				return sb.String()
			}
		}
		return synthesizeForwardStatement(c, dialect)

	case diff.ActionAddIndex:
		if idx, ok := c.NewValue.(*model.Index); ok && dialect == model.DialectPostgres {
			unique := ""
			if idx.IsUnique {
				unique = "UNIQUE "
			}
			pred := ""
			if idx.Predicate != "" {
				pred = fmt.Sprintf(" WHERE %s", idx.Predicate)
			}
			return fmt.Sprintf("CREATE %sINDEX CONCURRENTLY IF NOT EXISTS %s ON %s (%s)%s;",
				unique, idx.Name, c.TableName, strings.Join(idx.Columns, ", "), pred)
		}
		return synthesizeForwardStatement(c, dialect)

	default:
		return synthesizeForwardStatement(c, dialect)
	}
}
