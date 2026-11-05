package diff

import (
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

// ClassifySafety analyzes each change in the diff and assigns a severity, hazard explanation, and remediation recipe.
func ClassifySafety(diff *SchemaDiff) {
	for _, c := range diff.Changes {
		classifyChange(c, diff.TargetDialect)
	}
}

func classifyChange(c *SchemaChange, dialect model.Dialect) {
	switch c.Action {
	case ActionDropTable:
		c.Severity = SeverityCritical
		c.HazardReason = fmt.Sprintf("Table %q will be dropped permanently along with all its data, constraints, and indexes.", c.TableName)
		c.Remediation = "Archive data to cold storage first, rename table to 'deprecated_" + c.TableName + "' for one release cycle, then drop during scheduled maintenance."

	case ActionDropColumn:
		c.Severity = SeverityCritical
		c.HazardReason = fmt.Sprintf("Column %q on table %q will be dropped permanently. Any existing data in this column cannot be recovered.", c.ColumnName, c.TableName)
		c.Remediation = "Deprecate column in application code first by removing all reads and writes. Verify zero database traffic touches this column before dropping."

	case ActionAlterColType:
		c.Severity = SeverityHighLock
		oldType := fmt.Sprintf("%v", c.OldValue)
		newType := fmt.Sprintf("%v", c.NewValue)
		c.HazardReason = fmt.Sprintf("Altering column %q on table %q from %s to %s requires a table rewrite and acquires an ACCESS EXCLUSIVE lock, blocking reads and writes.", c.ColumnName, c.TableName, oldType, newType)
		c.Remediation = "Follow the expand/contract pattern: add a new column with the target type, backfill data in batches, dual-write in application code, switch reads to new column, then drop old column."

	case ActionSetNotNull:
		c.Severity = SeverityHighLock
		c.HazardReason = fmt.Sprintf("Setting NOT NULL on column %q in existing table %q requires a full table scan and table lock to verify existing rows.", c.ColumnName, c.TableName)
		c.Remediation = "Add a CHECK (column IS NOT NULL) constraint marked NOT VALID, then validate it in a separate transaction using VALIDATE CONSTRAINT without blocking writes."

	case ActionAddColumn:
		if col, ok := c.NewValue.(*model.Column); ok {
			if !col.IsNullable && col.DefaultValue == nil && !col.IsIdentity {
				c.Severity = SeverityHighLock
				c.HazardReason = fmt.Sprintf("Adding a NOT NULL column without a default value will fail immediately on populated table %q.", c.TableName)
				c.Remediation = "Add column as nullable, backfill values in batches, then add a NOT VALID check constraint and validate it concurrently."
			} else {
				c.Severity = SeveritySafe
				c.HazardReason = "Adding a nullable column or a column with a constant default in PostgreSQL 11+ is a metadata-only change."
				c.Remediation = "Safe to run in production."
			}
		} else {
			c.Severity = SeveritySafe
			c.HazardReason = "Column addition."
			c.Remediation = "Safe to run in production."
		}

	case ActionAddIndex:
		if idx, ok := c.NewValue.(*model.Index); ok {
			if dialect == model.DialectPostgres && !strings.Contains(strings.ToLower(idx.Definition), "concurrently") {
				c.Severity = SeverityHighLock
				c.HazardReason = fmt.Sprintf("Standard CREATE INDEX on %q acquires a SHARE lock, blocking concurrent INSERT, UPDATE, and DELETE operations.", c.TableName)
				c.Remediation = "Use CREATE INDEX CONCURRENTLY to build the index without blocking writes. Note that concurrent index creation must run outside transaction blocks."
			} else {
				c.Severity = SeveritySafe
				c.HazardReason = "Index created concurrently."
				c.Remediation = "Safe to apply."
			}
		} else {
			c.Severity = SeverityHighLock
			c.HazardReason = "Index creation may hold table locks."
			c.Remediation = "Use concurrent index creation."
		}

	case ActionDropIndex:
		c.Severity = SeverityWarning
		c.HazardReason = fmt.Sprintf("Dropping index %q may cause query performance regressions if existing workloads rely on it.", c.IndexName)
		c.Remediation = "Verify index scan count in pg_stat_user_indexes or MySQL performance schema over at least 14 days before dropping."

	case ActionDropForeignKey, ActionDropUniqueKey, ActionDropCheck, ActionDropPrimaryKey:
		c.Severity = SeverityWarning
		c.HazardReason = fmt.Sprintf("Dropping integrity constraint %q removes database-level invariants, which may allow invalid data.", c.ConstraintName)
		c.Remediation = "Ensure application code or a new replacement constraint enforces the required data invariants."

	case ActionDropNotNull:
		c.Severity = SeverityWarning
		c.HazardReason = fmt.Sprintf("Allowing NULLs on column %q might introduce unexpected null values into application code expecting non-null data.", c.ColumnName)
		c.Remediation = "Ensure application logic gracefully handles null values for this field."

	case ActionAddTable:
		c.Severity = SeveritySafe
		c.HazardReason = "Creating a new table does not impact existing tables or live traffic."
		c.Remediation = "Safe to apply."

	case ActionAddForeignKey, ActionAddUniqueKey, ActionAddCheck, ActionAddPrimaryKey:
		c.Severity = SeverityWarning
		c.HazardReason = fmt.Sprintf("Adding constraint %q requires validating all existing table rows.", c.ConstraintName)
		c.Remediation = "For foreign keys and checks in PostgreSQL, add with NOT VALID first, then run VALIDATE CONSTRAINT."

	case ActionAddEnumType, ActionAddEnumValue:
		c.Severity = SeveritySafe
		c.HazardReason = "Adding an enum type or appending an enum value does not lock tables."
		c.Remediation = "Safe to apply."

	case ActionDropEnumType:
		c.Severity = SeverityWarning
		c.HazardReason = fmt.Sprintf("Dropping enum type %q will fail if any table column still depends on it.", c.EnumName)
		c.Remediation = "Confirm no columns reference this enum type before dropping."

	case ActionMissingFKIndex:
		c.Severity = SeverityWarning

	default:
		c.Severity = SeveritySafe
		c.HazardReason = "Routine schema modification."
		c.Remediation = "Safe to apply."
	}
}
