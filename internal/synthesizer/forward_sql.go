package synthesizer

import (
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
	"github.com/alexandrmotologa/schemaguard/internal/model"
)

// GenerateForwardSQL produces executable forward migration DDL from a schema diff.
func GenerateForwardSQL(d *diff.SchemaDiff, opts Options) string {
	statements := make([]string, 0, len(d.Changes))

	for _, c := range d.Changes {
		var stmt string
		if opts.SafeRewrite {
			stmt = SynthesizeSafeRewrite(c, opts.Dialect)
		} else {
			stmt = synthesizeForwardStatement(c, opts.Dialect)
		}
		if stmt != "" {
			statements = append(statements, stmt)
		}
	}

	title := "SchemaGuard Forward Migration Script"
	if opts.SafeRewrite {
		title = "SchemaGuard Zero-Downtime Safe Migration Script (Expand & Contract)"
	}

	return WrapWithSafetyGuards(statements, title, opts)
}

func synthesizeForwardStatement(c *diff.SchemaChange, dialect model.Dialect) string {
	switch c.Action {
	case diff.ActionAddEnumType:
		if enum, ok := c.NewValue.(*model.Enum); ok {
			quotedVals := make([]string, 0, len(enum.Values))
			for _, v := range enum.Values {
				quotedVals = append(quotedVals, fmt.Sprintf("'%s'", v))
			}
			return fmt.Sprintf("CREATE TYPE %s AS ENUM (%s);", enum.Name, strings.Join(quotedVals, ", "))
		}
		return ""

	case diff.ActionAddEnumValue:
		val := fmt.Sprintf("%v", c.NewValue)
		return fmt.Sprintf("ALTER TYPE %s ADD VALUE IF NOT EXISTS '%s';", c.EnumName, val)

	case diff.ActionAddTable:
		if table, ok := c.NewValue.(*model.Table); ok {
			return formatCreateTableSQL(table, dialect)
		}
		return ""

	case diff.ActionAddColumn:
		if col, ok := c.NewValue.(*model.Column); ok {
			clause := formatColumnSpec(col, dialect)
			return fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s;", c.TableName, clause)
		}
		return ""

	case diff.ActionAlterColType:
		newType := fmt.Sprintf("%v", c.NewValue)
		if dialect == model.DialectMySQL {
			return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s %s;", c.TableName, c.ColumnName, newType)
		}
		// PostgreSQL with safe type cast USING
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s TYPE %s USING %s::%s;", c.TableName, c.ColumnName, newType, c.ColumnName, newType)

	case diff.ActionSetNotNull:
		if dialect == model.DialectMySQL {
			if col, ok := c.NewValue.(*model.Column); ok {
				return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s %s NOT NULL;", c.TableName, c.ColumnName, col.DataType)
			}
			return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s NOT NULL;", c.TableName, c.ColumnName)
		}
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL;", c.TableName, c.ColumnName)

	case diff.ActionDropNotNull:
		if dialect == model.DialectMySQL {
			if col, ok := c.OldValue.(*model.Column); ok {
				return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s %s NULL;", c.TableName, c.ColumnName, col.DataType)
			}
			return fmt.Sprintf("ALTER TABLE %s MODIFY COLUMN %s NULL;", c.TableName, c.ColumnName)
		}
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP NOT NULL;", c.TableName, c.ColumnName)

	case diff.ActionSetDefault:
		defVal := formatVal(c.NewValue)
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET DEFAULT %s;", c.TableName, c.ColumnName, defVal)

	case diff.ActionDropDefault:
		return fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s DROP DEFAULT;", c.TableName, c.ColumnName)

	case diff.ActionAddPrimaryKey:
		if pk, ok := c.NewValue.(*model.PrimaryKey); ok {
			return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s PRIMARY KEY (%s);", c.TableName, pk.Name, strings.Join(pk.Columns, ", "))
		}
		return ""

	case diff.ActionDropPrimaryKey:
		if dialect == model.DialectMySQL {
			return fmt.Sprintf("ALTER TABLE %s DROP PRIMARY KEY;", c.TableName)
		}
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", c.TableName, c.ConstraintName)

	case diff.ActionAddUniqueKey:
		if u, ok := c.NewValue.(*model.UniqueKey); ok {
			return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s UNIQUE (%s);", c.TableName, u.Name, strings.Join(u.Columns, ", "))
		}
		return ""

	case diff.ActionDropUniqueKey:
		if dialect == model.DialectMySQL {
			return fmt.Sprintf("ALTER TABLE %s DROP INDEX %s;", c.TableName, c.ConstraintName)
		}
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", c.TableName, c.ConstraintName)

	case diff.ActionAddForeignKey:
		if fk, ok := c.NewValue.(*model.ForeignKey); ok {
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

	case diff.ActionDropForeignKey:
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", c.TableName, c.ConstraintName)

	case diff.ActionAddIndex:
		if idx, ok := c.NewValue.(*model.Index); ok {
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

	case diff.ActionDropIndex:
		if dialect == model.DialectPostgres {
			return fmt.Sprintf("DROP INDEX CONCURRENTLY IF EXISTS %s;", c.IndexName)
		}
		return fmt.Sprintf("DROP INDEX %s ON %s;", c.IndexName, c.TableName)

	case diff.ActionAddCheck:
		if chk, ok := c.NewValue.(*model.CheckConstraint); ok {
			return fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s CHECK (%s);", c.TableName, chk.Name, chk.Clause)
		}
		return ""

	case diff.ActionDropCheck:
		return fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s;", c.TableName, c.ConstraintName)

	case diff.ActionDropColumn:
		return fmt.Sprintf("-- WARNING: CRITICAL DATA LOSS HAZARD\nALTER TABLE %s DROP COLUMN %s;", c.TableName, c.ColumnName)

	case diff.ActionDropTable:
		return fmt.Sprintf("-- WARNING: CRITICAL DATA LOSS HAZARD\nDROP TABLE IF EXISTS %s CASCADE;", c.TableName)

	case diff.ActionDropEnumType:
		return fmt.Sprintf("DROP TYPE IF EXISTS %s;", c.EnumName)

	default:
		return ""
	}
}

func formatVal(v any) string {
	if v == nil {
		return ""
	}
	if sPtr, ok := v.(*string); ok {
		if sPtr == nil {
			return ""
		}
		return *sPtr
	}
	return fmt.Sprintf("%v", v)
}

func formatCreateTableSQL(table *model.Table, dialect model.Dialect) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("CREATE TABLE %s (\n", table.Name))

	defs := make([]string, 0)
	for _, colName := range table.ColumnOrder {
		col := table.Columns[colName]
		defs = append(defs, "    "+formatColumnSpec(col, dialect))
	}

	if table.PrimaryKey != nil && len(table.PrimaryKey.Columns) > 0 {
		defs = append(defs, fmt.Sprintf("    CONSTRAINT %s PRIMARY KEY (%s)", table.PrimaryKey.Name, strings.Join(table.PrimaryKey.Columns, ", ")))
	}

	for _, u := range table.UniqueKeys {
		defs = append(defs, fmt.Sprintf("    CONSTRAINT %s UNIQUE (%s)", u.Name, strings.Join(u.Columns, ", ")))
	}

	for _, chk := range table.Checks {
		defs = append(defs, fmt.Sprintf("    CONSTRAINT %s CHECK (%s)", chk.Name, chk.Clause))
	}

	sb.WriteString(strings.Join(defs, ",\n"))
	sb.WriteString("\n);")

	// Post-table FKs and Indexes
	for _, fk := range table.ForeignKeys {
		var fkSb strings.Builder
		fkSb.WriteString(fmt.Sprintf("\n\nALTER TABLE %s ADD CONSTRAINT %s FOREIGN KEY (%s) REFERENCES %s (%s)",
			table.Name, fk.Name, strings.Join(fk.Columns, ", "), fk.ForeignTable, strings.Join(fk.ForeignColumns, ", ")))
		if fk.OnDelete != "" && fk.OnDelete != "NO ACTION" {
			fkSb.WriteString(fmt.Sprintf(" ON DELETE %s", fk.OnDelete))
		}
		if fk.OnUpdate != "" && fk.OnUpdate != "NO ACTION" {
			fkSb.WriteString(fmt.Sprintf(" ON UPDATE %s", fk.OnUpdate))
		}
		fkSb.WriteString(";")
		sb.WriteString(fkSb.String())
	}

	return sb.String()
}

func formatColumnSpec(col *model.Column, dialect model.Dialect) string {
	var sb strings.Builder
	sb.WriteString(col.Name)
	sb.WriteString(" ")
	sb.WriteString(col.DataType)

	if col.IsIdentity {
		if dialect == model.DialectPostgres {
			sb.WriteString(" GENERATED ALWAYS AS IDENTITY")
		} else {
			sb.WriteString(" AUTO_INCREMENT")
		}
	} else {
		if !col.IsNullable {
			sb.WriteString(" NOT NULL")
		}
		if col.DefaultValue != nil {
			sb.WriteString(" DEFAULT ")
			sb.WriteString(*col.DefaultValue)
		}
	}

	return sb.String()
}
