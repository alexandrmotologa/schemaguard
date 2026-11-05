package synthesizer

import (
	"strings"
	"testing"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
	"github.com/alexandrmotologa/schemaguard/internal/model"
)

func TestForwardAndRollbackSynthesis(t *testing.T) {
	// Source schema
	source := model.NewDatabaseSchema(model.DialectPostgres, "prod")
	users := model.NewTable("users")
	users.AddColumn(&model.Column{Name: "id", DataType: "integer", IsNullable: false})
	users.AddColumn(&model.Column{Name: "email", DataType: "varchar(255)", IsNullable: false})
	users.AddColumn(&model.Column{Name: "age", DataType: "integer", IsNullable: true})
	users.PrimaryKey = &model.PrimaryKey{Name: "users_pkey", Columns: []string{"id"}}
	source.AddTable(users)

	// Target schema:
	// - Age altered to bigint
	// - New column avatar_url added
	// - New table orders added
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
	orders.PrimaryKey = &model.PrimaryKey{Name: "orders_pkey", Columns: []string{"id"}}
	target.AddTable(orders)

	d := diff.Compare(source, target)
	opts := DefaultOptions(model.DialectPostgres)

	forwardSQL := GenerateForwardSQL(d, opts)
	rollbackSQL := GenerateRollbackSQL(d, opts)

	// Check Forward SQL
	if !strings.Contains(forwardSQL, "SET lock_timeout = '2s';") {
		t.Errorf("forward SQL missing lock_timeout guard")
	}
	if !strings.Contains(forwardSQL, "CREATE TABLE orders") {
		t.Errorf("forward SQL missing CREATE TABLE orders")
	}
	if !strings.Contains(forwardSQL, "ALTER TABLE users ADD COLUMN avatar_url text;") {
		t.Errorf("forward SQL missing ADD COLUMN avatar_url")
	}
	if !strings.Contains(forwardSQL, "ALTER TABLE users ALTER COLUMN age TYPE bigint USING age::bigint;") {
		t.Errorf("forward SQL missing ALTER COLUMN age TYPE bigint")
	}

	// Check Rollback SQL
	if !strings.Contains(rollbackSQL, "DROP TABLE IF EXISTS orders CASCADE;") {
		t.Errorf("rollback SQL missing DROP TABLE orders")
	}
	if !strings.Contains(rollbackSQL, "ALTER TABLE users DROP COLUMN avatar_url;") {
		t.Errorf("rollback SQL missing DROP COLUMN avatar_url")
	}
	if !strings.Contains(rollbackSQL, "ALTER TABLE users ALTER COLUMN age TYPE integer USING age::integer;") {
		t.Errorf("rollback SQL missing revert to integer")
	}

	// Test Safe Rewrite Mode
	optsSafe := DefaultOptions(model.DialectPostgres)
	optsSafe.SafeRewrite = true
	safeSQL := GenerateForwardSQL(d, optsSafe)

	if !strings.Contains(safeSQL, "ZERO-DOWNTIME EXPAND & CONTRACT") {
		t.Errorf("safe rewrite SQL missing EXPAND & CONTRACT comment")
	}
	if !strings.Contains(safeSQL, "ALTER TABLE users ADD COLUMN age_v2 bigint;") {
		t.Errorf("safe rewrite SQL missing age_v2 temporary column")
	}
}
