package runner

import (
	"testing"
)

func TestCleanScriptStatements(t *testing.T) {
	script := `
-- Header comment
SET lock_timeout = '2s';
-- Create table comment
CREATE TABLE test (id integer);

ALTER TABLE test ADD COLUMN name text;
`
	stmts := cleanScriptStatements(script)
	if len(stmts) != 3 {
		t.Fatalf("expected 3 statements, got %d: %v", len(stmts), stmts)
	}

	if stmts[0] != "SET lock_timeout = '2s'" {
		t.Errorf("unexpected statement 0: %q", stmts[0])
	}
	if stmts[1] != "CREATE TABLE test (id integer)" {
		t.Errorf("unexpected statement 1: %q", stmts[1])
	}
	if stmts[2] != "ALTER TABLE test ADD COLUMN name text" {
		t.Errorf("unexpected statement 2: %q", stmts[2])
	}
}
