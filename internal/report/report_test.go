package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
)

func TestGenerateMarkdownAndSARIF(t *testing.T) {
	d := &diff.SchemaDiff{
		SourceName: "prod",
		TargetName: "staging",
		Stats: diff.DiffStats{
			TotalChanges:  2,
			CriticalCount: 1,
			HighLockCount: 1,
		},
		Changes: []*diff.SchemaChange{
			{
				Action:       diff.ActionDropColumn,
				TableName:    "users",
				ColumnName:   "phone",
				Severity:     diff.SeverityCritical,
				Description:  "Drop column users.phone",
				HazardReason: "Permanent data loss",
				Remediation:  "Deprecate column first",
			},
			{
				Action:       diff.ActionAlterColType,
				TableName:    "orders",
				ColumnName:   "total",
				Severity:     diff.SeverityHighLock,
				Description:  "Alter total numeric(10,2) to numeric(14,4)",
				HazardReason: "Table rewrite lock",
				Remediation:  "Use expand and contract",
			},
		},
	}

	// 1. Test Markdown
	md := GenerateMarkdown(d, "SELECT 1;", "SELECT 2;")
	if !strings.Contains(md, "## SchemaGuard Drift Audit & Safety Report") {
		t.Errorf("markdown missing header")
	}
	if !strings.Contains(md, "Drop column users.phone") {
		t.Errorf("markdown missing change description")
	}

	// 2. Test SARIF
	sarifJSON, err := GenerateSARIF(d)
	if err != nil {
		t.Fatalf("unexpected SARIF error: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(sarifJSON), &parsed); err != nil {
		t.Fatalf("invalid JSON SARIF: %v", err)
	}

	runs, ok := parsed["runs"].([]any)
	if !ok || len(runs) == 0 {
		t.Fatalf("expected runs in SARIF")
	}
}
