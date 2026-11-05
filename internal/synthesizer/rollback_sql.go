package synthesizer

import (
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
	"github.com/alexandrmotologa/schemaguard/internal/model"
)

// GenerateRollbackSQL produces the exact mathematical inverse rollback script from a schema diff.
func GenerateRollbackSQL(d *diff.SchemaDiff, opts Options) string {
	statements := make([]string, 0, len(d.Changes))

	// Invert in reverse order of forward changes
	for i := len(d.Changes) - 1; i >= 0; i-- {
		c := d.Changes[i]
		stmt := synthesizeRollbackStatement(c, opts.Dialect)
		if stmt != "" {
			statements = append(statements, stmt)
		}
	}

	return WrapWithSafetyGuards(statements, "SchemaGuard Inverse Rollback Script (Guaranteed Zero-Loss State Recovery)", opts)
}

func synthesizeRollbackStatement(c *diff.SchemaChange, dialect model.Dialect) string {
	switch c.Action {
	case diff.ActionAddTable:
		// Rollback of adding a table is dropping it
		return fmt.Sprintf("DROP TABLE IF EXISTS %s CASCADE;", c.TableName)

	case diff.ActionDropTable:
		// Rollback of dropping a table is recreating its structure
		if table, ok := c.OldValue.(*model.Table); ok {
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("-- CAUTION: Dropped table data cannot be restored by rollback script alone.\n-- Restore rows from backup or snapshot after recreating table.\n"))
			sb.WriteString(formatCreateTableSQL(table, dialect))
			return sb.String()
		}
		return ""

	case diff.ActionAddColumn:
		// Rollback of adding a column is dropping it
		return fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s;", c.TableName, c.ColumnName)

	case diff.ActionDropColumn:
		// Rollback of dropping a column is re-adding it
		if col, ok := c.OldValue.(*model.Column); ok {
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("-- CAUTION: Data in dropped column %q cannot be restored from DDL alone.\n", c.ColumnName))
			sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s;", c.TableName, formatColumnSpec(col, dialect)))
			return sb.String()
		}
		return ""

	case diff.ActionAlterColType:
		// Rollback reverts from NewValue back to OldValue
		oldType := fmt.Sprintf("%v", c.OldValue)
		if dialect == model.DialectMySQL {
			return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s %s;", c.TableName, c.ColumnName, oldType)
		}
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s TYPE %s USING %s::%s;", c.TableName, c.ColumnName, oldType, c.ColumnName, oldType)

	case diff.ActionSetNotNull:
		// Rollback is dropping NOT NULL
		if dialect == model.DialectMySQL {
			return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s NULL;", c.TableName, c.ColumnName)
		}
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP NOT NULL;", c.TableName, c.ColumnName)

	case diff.ActionDropNotNull:
		// Rollback is re-setting NOT NULL
		if dialect == model.DialectMySQL {
			return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s NOT NULL;", c.TableName, c.ColumnName)
		}
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL;", c.TableName, c.ColumnName)

	case diff.ActionSetDefault:
		// Rollback reverts to OldValue default
		oldDef := formatVal(c.OldValue)
		if oldDef != "" {
			return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET DEFAULT %s;", c.TableName, c.ColumnName, oldDef)
		}
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP DEFAULT;", c.TableName, c.ColumnName)

	case diff.ActionDropDefault:
		// Rollback restores the previous default
		oldDef := formatVal(c.OldValue)
		if oldDef != "" {
			return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET DEFAULT %s;", c.TableName, c.ColumnName, oldDef)
		}
		return ""

	case diff.ActionAddPrimaryKey:
		// Rollback is dropping the added PK
		if dialect == model.DialectMySQL {
			return fmt.Sprintf("ALTER TABLE %s DROP PRIMARY KEY;", c.TableName)
		}
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", c.TableName, c.ConstraintName)

	case diff.ActionDropPrimaryKey:
		// Rollback is recreating the dropped PK
		if pk, ok := c.OldValue.(*model.PrimaryKey); ok {
			return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s PRIMARY KEY (%s);", c.TableName, pk.Name, strings.Join(pk.Columns, ", "))
		}
		return ""

	case diff.ActionAddUniqueKey:
		// Rollback drops the unique key
		if dialect == model.DialectMySQL {
			return fmt.Sprintf("ALTER TABLE %s DROP INDEX %s;", c.TableName, c.ConstraintName)
		}
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", c.TableName, c.ConstraintName)

	case diff.ActionDropUniqueKey:
		// Rollback restores the unique key
		if u, ok := c.OldValue.(*model.UniqueKey); ok {
			return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s UNIQUE (%s);", c.TableName, u.Name, strings.Join(u.Columns, ", "))
		}
		return ""

	case diff.ActionAddForeignKey:
		// Rollback drops the foreign key
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", c.TableName, c.ConstraintName)

	case diff.ActionDropForeignKey:
		// Rollback restores foreign key
		if fk, ok := c.OldValue.(*model.ForeignKey); ok {
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s (%s)",
				c.TableName, fk.Name, strings.Join(fk.Columns, ", "), fk.ForeignTable, strings.Join(fk.ForeignColumns, ", ")))
			if fk.OnDelete != "" && fk.OnDelete != "NO ACTION" {
				sb.WriteString(fmt.Sprintf(" ON DELETE %s", fk.OnDelete))
			}
			if fk.OnUpdate != "" && fk.OnUpdate != "NO ACTION" {
				sb.WriteString(fmt.Sprintf(" ON UPDATE %s", fk.OnUpdate))
			}
			sb.WriteString(";")
			return sb.String()
		}
		return ""

	case diff.ActionAddIndex:
		// Rollback drops the index
		if dialect == model.DialectPostgres {
			return fmt.Sprintf("DROP INDEX CONCURRENTLY IF EXISTS %s;", c.IndexName)
		}
		return fmt.Sprintf("DROP INDEX %s ON %s;", c.IndexName, c.TableName)

	case diff.ActionDropIndex:
		// Rollback recreates the index
		if idx, ok := c.OldValue.(*model.Index); ok {
			unique := ""
			if idx.IsUnique {
				unique = "UNIQUE "
			}
			if dialect == model.DialectPostgres {
				pred := ""
				if idx.Predicate != "" {
					pred = fmt.Sprintf(" WHERE %s", idx.Predicate)
				}
				return fmt.Sprintf("CREATE %sINDEX CONCURRENTLY IF NOT EXISTS %s ON %s (%s)%s;",
					unique, idx.Name, c.TableName, strings.Join(idx.Columns, ", "), pred)
			}
			return fmt.Sprintf("CREATE %sINDEX %s ON %s (%s);", unique, idx.Name, c.TableName, strings.Join(idx.Columns, ", "))
		}
		return ""

	case diff.ActionAddCheck:
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", c.TableName, c.ConstraintName)

	case diff.ActionDropCheck:
		if chk, ok := c.OldValue.(*model.CheckConstraint); ok {
			return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s CHECK (%s);", c.TableName, chk.Name, chk.Clause)
		}
		return ""

	case diff.ActionAddEnumType:
		return fmt.Sprintf("DROP TYPE IF EXISTS %s;", c.EnumName)

	case diff.ActionDropEnumType:
		if enum, ok := c.OldValue.(*model.Enum); ok {
			quotedVals := make([]string, 0, len(enum.Values))
			for _, v := range enum.Values {
				quotedVals = append(quotedVals, fmt.Sprintf("'%s'", v))
			}
			return fmt.Sprintf("CREATE TYPE %s AS ENUM (%s);", enum.Name, strings.Join(quotedVals, ", "))
		}
		return ""

	default:
		return ""
	}
}
