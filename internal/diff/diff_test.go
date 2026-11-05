package diff

import (
	"testing"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

func TestDiffAndSafetyClassification(t *testing.T) {
	// Source: Existing production schema
	source := model.NewDatabaseSchema(model.DialectPostgres, "production")

	users := model.NewTable("users")
	users.AddColumn(&model.Column{Name: "id", DataType: "integer", IsNullable: false})
	users.AddColumn(&model.Column{Name: "email", DataType: "varchar(255)", IsNullable: false})
	users.AddColumn(&model.Column{Name: "legacy_field", DataType: "text", IsNullable: true})
	users.AddColumn(&model.Column{Name: "age", DataType: "integer", IsNullable: true})
	users.PrimaryKey = &model.PrimaryKey{Name: "users_pkey", Columns: []string{"id"}}
	source.AddTable(users)

	oldTable := model.NewTable("deprecated_logs")
	oldTable.AddColumn(&model.Column{Name: "id", DataType: "bigint", IsNullable: false})
	source.AddTable(oldTable)

	// Target: Staging schema with drift
	// - Drop table 'deprecated_logs' -> CRITICAL
	// - Drop column 'legacy_field' -> CRITICAL
	// - Alter column 'age' integer -> bigint -> HIGH_LOCK
	// - Add column 'avatar_url' nullable -> SAFE
	// - Add table 'orders' -> SAFE
	target := model.NewDatabaseSchema(model.DialectPostgres, "staging")

	usersTarget := model.NewTable("users")
	usersTarget.AddColumn(&model.Column{Name: "id", DataType: "integer", IsNullable: false})
	usersTarget.AddColumn(&model.Column{Name: "email", DataType: "varchar(255)", IsNullable: false})
	usersTarget.AddColumn(&model.Column{Name: "age", DataType: "bigint", IsNullable: true})
	usersTarget.AddColumn(&model.Column{Name: "avatar_url", DataType: "text", IsNullable: true})
	usersTarget.PrimaryKey = &model.PrimaryKey{Name: "users_pkey", Columns: []string{"id"}}
	target.AddTable(usersTarget)

	orders := model.NewTable("orders")
	orders.AddColumn(&model.Column{Name: "id", DataType: "bigint", IsNullable: false})
	orders.AddColumn(&model.Column{Name: "user_id", DataType: "integer", IsNullable: false})
	orders.PrimaryKey = &model.PrimaryKey{Name: "orders_pkey", Columns: []string{"id"}}
	target.AddTable(orders)

	diffResult := Compare(source, target)

	if diffResult.Stats.CriticalCount != 2 {
		t.Errorf("expected 2 CRITICAL changes (drop table, drop col), got %d", diffResult.Stats.CriticalCount)
	}
	if diffResult.Stats.HighLockCount != 1 {
		t.Errorf("expected 1 HIGH_LOCK change (alter col type), got %d", diffResult.Stats.HighLockCount)
	}
	if diffResult.Stats.TablesAdded != 1 {
		t.Errorf("expected 1 table added, got %d", diffResult.Stats.TablesAdded)
	}
	if diffResult.Stats.TablesDropped != 1 {
		t.Errorf("expected 1 table dropped, got %d", diffResult.Stats.TablesDropped)
	}

	// Verify specific change actions and severities
	foundDropTable := false
	foundDropCol := false
	foundAlterType := false

	for _, c := range diffResult.Changes {
		if c.Action == ActionDropTable && c.TableName == "deprecated_logs" {
			foundDropTable = true
			if c.Severity != SeverityCritical {
				t.Errorf("expected DROP_TABLE to be CRITICAL, got %s", c.Severity)
			}
		}
		if c.Action == ActionDropColumn && c.ColumnName == "legacy_field" {
			foundDropCol = true
			if c.Severity != SeverityCritical {
				t.Errorf("expected DROP_COLUMN to be CRITICAL, got %s", c.Severity)
			}
		}
		if c.Action == ActionAlterColType && c.ColumnName == "age" {
			foundAlterType = true
			if c.Severity != SeverityHighLock {
				t.Errorf("expected ALTER_COLUMN_TYPE to be HIGH_LOCK, got %s", c.Severity)
			}
		}
	}

	if !foundDropTable || !foundDropCol || !foundAlterType {
		t.Errorf("missing expected changes: dropTable=%v, dropCol=%v, alterType=%v", foundDropTable, foundDropCol, foundAlterType)
	}
}

func TestAuditMissingFKIndex(t *testing.T) {
	source := model.NewDatabaseSchema(model.DialectPostgres, "src")
	target := model.NewDatabaseSchema(model.DialectPostgres, "tgt")

	parent := model.NewTable("parents")
	parent.AddColumn(&model.Column{Name: "id", DataType: "integer", IsNullable: false})
	parent.PrimaryKey = &model.PrimaryKey{Name: "parents_pkey", Columns: []string{"id"}}
	target.AddTable(parent)

	child := model.NewTable("children")
	child.AddColumn(&model.Column{Name: "id", DataType: "integer", IsNullable: false})
	child.AddColumn(&model.Column{Name: "parent_id", DataType: "integer", IsNullable: false})
	child.PrimaryKey = &model.PrimaryKey{Name: "children_pkey", Columns: []string{"id"}}
	child.ForeignKeys["fk_child_parent"] = &model.ForeignKey{
		Name:           "fk_child_parent",
		Columns:        []string{"parent_id"},
		ForeignTable:   "parents",
		ForeignColumns: []string{"id"},
	}
	target.AddTable(child)

	d := Compare(source, target)
	foundMissingFK := false
	for _, c := range d.Changes {
		if c.Action == ActionMissingFKIndex && c.ConstraintName == "fk_child_parent" {
			foundMissingFK = true
			if c.Severity != SeverityWarning {
				t.Errorf("expected SeverityWarning, got %s", c.Severity)
			}
		}
	}

	if !foundMissingFK {
		t.Errorf("expected missing FK index warning for fk_child_parent, but was not flagged")
	}
}
