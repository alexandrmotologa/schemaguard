package diff

import (
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

// ChangeAction identifies the type of schema alteration.
type ChangeAction string

const (
	ActionAddTable      ChangeAction = "ADD_TABLE"
	ActionDropTable     ChangeAction = "DROP_TABLE"
	ActionAddColumn     ChangeAction = "ADD_COLUMN"
	ActionDropColumn    ChangeAction = "DROP_COLUMN"
	ActionAlterColType  ChangeAction = "ALTER_COLUMN_TYPE"
	ActionSetNotNull    ChangeAction = "SET_NOT_NULL"
	ActionDropNotNull   ChangeAction = "DROP_NOT_NULL"
	ActionSetDefault    ChangeAction = "SET_DEFAULT"
	ActionDropDefault   ChangeAction = "DROP_DEFAULT"
	ActionAddPrimaryKey ChangeAction = "ADD_PRIMARY_KEY"
	ActionDropPrimaryKey ChangeAction = "DROP_PRIMARY_KEY"
	ActionAddForeignKey ChangeAction = "ADD_FOREIGN_KEY"
	ActionDropForeignKey ChangeAction = "DROP_FOREIGN_KEY"
	ActionAddUniqueKey  ChangeAction = "ADD_UNIQUE_KEY"
	ActionDropUniqueKey ChangeAction = "DROP_UNIQUE_KEY"
	ActionAddIndex      ChangeAction = "ADD_INDEX"
	ActionDropIndex     ChangeAction = "DROP_INDEX"
	ActionAddCheck      ChangeAction = "ADD_CHECK_CONSTRAINT"
	ActionDropCheck     ChangeAction = "DROP_CHECK_CONSTRAINT"
	ActionAddEnumType   ChangeAction = "ADD_ENUM_TYPE"
	ActionDropEnumType  ChangeAction = "DROP_ENUM_TYPE"
	ActionAddEnumValue  ChangeAction = "ADD_ENUM_VALUE"
	ActionMissingFKIndex ChangeAction = "MISSING_FK_INDEX"
)

// SafetySeverity categorizes the migration hazard of a change.
type SafetySeverity string

const (
	SeverityCritical SafetySeverity = "CRITICAL"  // Permanent data loss (DROP TABLE, DROP COLUMN)
	SeverityHighLock SafetySeverity = "HIGH_LOCK" // ACCESS EXCLUSIVE lock / full table rewrite
	SeverityWarning  SafetySeverity = "WARNING"   // Performance risk or constraint removal
	SeveritySafe     SafetySeverity = "SAFE"      // Zero-downtime compatible
)

// SchemaChange represents a single granular change between two schemas.
type SchemaChange struct {
	ID             string          `json:"id"`
	Action         ChangeAction    `json:"action"`
	TableName      string          `json:"table_name,omitempty"`
	ColumnName     string          `json:"column_name,omitempty"`
	ConstraintName string          `json:"constraint_name,omitempty"`
	IndexName      string          `json:"index_name,omitempty"`
	EnumName       string          `json:"enum_name,omitempty"`
	OldValue       any             `json:"old_value,omitempty"`
	NewValue       any             `json:"new_value,omitempty"`
	Description    string          `json:"description"`
	Severity       SafetySeverity  `json:"severity"`
	HazardReason   string          `json:"hazard_reason,omitempty"`
	Remediation    string          `json:"remediation,omitempty"`
}

// SchemaDiff holds the calculated set of changes and summary statistics.
type SchemaDiff struct {
	SourceDialect model.Dialect   `json:"source_dialect"`
	TargetDialect model.Dialect   `json:"target_dialect"`
	SourceName    string          `json:"source_name"`
	TargetName    string          `json:"target_name"`
	Changes       []*SchemaChange `json:"changes"`
	Stats         DiffStats       `json:"stats"`
}

// DiffStats provides counts of changes by severity and action.
type DiffStats struct {
	TotalChanges    int `json:"total_changes"`
	CriticalCount   int `json:"critical_count"`
	HighLockCount   int `json:"high_lock_count"`
	WarningCount    int `json:"warning_count"`
	SafeCount       int `json:"safe_count"`
	TablesAdded     int `json:"tables_added"`
	TablesDropped   int `json:"tables_dropped"`
	ColumnsAdded    int `json:"columns_added"`
	ColumnsDropped  int `json:"columns_dropped"`
	ColumnsModified int `json:"columns_modified"`
}

// GenerateID produces a unique identifier for a change.
func GenerateID(action ChangeAction, parts ...string) string {
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			clean = append(clean, strings.ToLower(p))
		}
	}
	return fmt.Sprintf("%s:%s", strings.ToLower(string(action)), strings.Join(clean, "."))
}
