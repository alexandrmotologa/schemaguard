package policy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
)

// RuleAction defines how a hazard is treated in policy enforcement.
type RuleAction string

const (
	RuleError RuleAction = "error" // Fails the CI/CD gate with exit code 1
	RuleWarn  RuleAction = "warn"  // Displays warning in output but allows gate to pass
	RuleAllow RuleAction = "allow" // Ignores hazard completely
)

// PolicyConfig defines team-level schema migration rules and allowances.
type PolicyConfig struct {
	Dialect            string                `json:"dialect"`
	LockTimeout        string                `json:"lock_timeout"`
	StatementTimeout   string                `json:"statement_timeout"`
	DropTable          RuleAction            `json:"drop_table"`
	DropColumn         RuleAction            `json:"drop_column"`
	AlterColumnType    RuleAction            `json:"alter_column_type"`
	MissingFKIndex     RuleAction            `json:"missing_fk_index"`
	AllowedDropTables  []string              `json:"allowed_drop_tables"`
	AllowedDropColumns []string              `json:"allowed_drop_columns"`
}

// DefaultPolicyConfig returns sensible enterprise defaults.
func DefaultPolicyConfig() *PolicyConfig {
	return &PolicyConfig{
		Dialect:            "postgres",
		LockTimeout:        "2s",
		StatementTimeout:   "60s",
		DropTable:          RuleError,
		DropColumn:         RuleError,
		AlterColumnType:    RuleWarn,
		MissingFKIndex:     RuleWarn,
		AllowedDropTables:  []string{"tmp_*", "temp_*"},
		AllowedDropColumns: []string{},
	}
}

// LoadConfig loads policy from a JSON or YAML file, or returns default if not found.
func LoadConfig(path string) (*PolicyConfig, error) {
	cfg := DefaultPolicyConfig()

	if path == "" {
		// Look for default file in current directory
		for _, name := range []string{".schemaguard.json", "schemaguard.json"} {
			if _, err := os.Stat(name); err == nil {
				path = name
				break
			}
		}
	}

	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading policy file %s: %w", path, err)
	}

	// Support simple JSON/YAML unmarshaling
	if err := json.Unmarshal(data, cfg); err != nil {
		// Attempt line-by-line fallback parsing if YAML
		parseSimpleYAML(string(data), cfg)
	}

	return cfg, nil
}

func parseSimpleYAML(content string, cfg *PolicyConfig) {
	lines := strings.Split(content, "\n")
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		parts := strings.SplitN(l, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(parts[0]))
		val := strings.Trim(strings.TrimSpace(parts[1]), "\"'")

		switch key {
		case "dialect":
			cfg.Dialect = val
		case "lock_timeout":
			cfg.LockTimeout = val
		case "statement_timeout":
			cfg.StatementTimeout = val
		case "drop_table":
			cfg.DropTable = RuleAction(val)
		case "drop_column":
			cfg.DropColumn = RuleAction(val)
		case "alter_column_type":
			cfg.AlterColumnType = RuleAction(val)
		case "missing_fk_index":
			cfg.MissingFKIndex = RuleAction(val)
		}
	}
}

// PolicyViolation details an unpermitted schema change.
type PolicyViolation struct {
	Change  *diff.SchemaChange `json:"change"`
	Rule    string             `json:"rule"`
	Message string             `json:"message"`
}

// EvaluationResult contains the outcome of checking a diff against team policy.
type EvaluationResult struct {
	Passed     bool              `json:"passed"`
	Violations []PolicyViolation `json:"violations"`
	Warnings   []PolicyViolation `json:"warnings"`
}

// Evaluate checks a SchemaDiff against a PolicyConfig.
func Evaluate(d *diff.SchemaDiff, cfg *PolicyConfig) *EvaluationResult {
	if cfg == nil {
		cfg = DefaultPolicyConfig()
	}

	res := &EvaluationResult{
		Passed:     true,
		Violations: make([]PolicyViolation, 0),
		Warnings:   make([]PolicyViolation, 0),
	}

	for _, c := range d.Changes {
		var action RuleAction

		switch c.Action {
		case diff.ActionDropTable:
			if matchesAnyPattern(c.TableName, cfg.AllowedDropTables) {
				continue
			}
			action = cfg.DropTable

		case diff.ActionDropColumn:
			colTarget := fmt.Sprintf("%s.%s", c.TableName, c.ColumnName)
			if matchesAnyPattern(c.ColumnName, cfg.AllowedDropColumns) || matchesAnyPattern(colTarget, cfg.AllowedDropColumns) {
				continue
			}
			action = cfg.DropColumn

		case diff.ActionAlterColType:
			action = cfg.AlterColumnType

		case diff.ActionMissingFKIndex:
			action = cfg.MissingFKIndex

		default:
			action = RuleAllow
		}

		if action == RuleError {
			res.Passed = false
			res.Violations = append(res.Violations, PolicyViolation{
				Change:  c,
				Rule:    string(c.Action),
				Message: fmt.Sprintf("Violates policy %s=error: %s", c.Action, c.Description),
			})
		} else if action == RuleWarn {
			res.Warnings = append(res.Warnings, PolicyViolation{
				Change:  c,
				Rule:    string(c.Action),
				Message: fmt.Sprintf("Policy warning %s=warn: %s", c.Action, c.Description),
			})
		}
	}

	return res
}

func matchesAnyPattern(name string, patterns []string) bool {
	for _, p := range patterns {
		if matched, _ := filepath.Match(p, name); matched {
			return true
		}
	}
	return false
}
