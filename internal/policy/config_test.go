package policy

import (
	"testing"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
)

func TestPolicyEvaluation(t *testing.T) {
	cfg := DefaultPolicyConfig()
	cfg.AllowedDropTables = []string{"temp_*"}

	d := &diff.SchemaDiff{
		Changes: []*diff.SchemaChange{
			{
				Action:      diff.ActionDropTable,
				TableName:   "temp_cache",
				Description: "Drop table temp_cache",
			},
			{
				Action:      diff.ActionDropTable,
				TableName:   "production_users",
				Description: "Drop table production_users",
			},
		},
	}

	result := Evaluate(d, cfg)

	if result.Passed {
		t.Fatalf("expected policy evaluation to fail on production_users, but passed")
	}

	if len(result.Violations) != 1 {
		t.Errorf("expected exactly 1 violation (production_users), got %d", len(result.Violations))
	}

	if result.Violations[0].Change.TableName != "production_users" {
		t.Errorf("expected violation on production_users, got %s", result.Violations[0].Change.TableName)
	}
}
