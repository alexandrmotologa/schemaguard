package report

import (
	"encoding/json"
	"fmt"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
)

// GenerateSARIF produces a standard SARIF 2.1.0 document for GitHub Code Scanning integration.
func GenerateSARIF(d *diff.SchemaDiff) (string, error) {
	rulesMap := make(map[string]bool)
	rules := make([]map[string]any, 0)
	results := make([]map[string]any, 0)

	for _, c := range d.Changes {
		if c.Severity == diff.SeveritySafe {
			continue // Skip safe changes from security alerts
		}

		ruleID := string(c.Action)
		if !rulesMap[ruleID] {
			rulesMap[ruleID] = true
			rules = append(rules, map[string]any{
				"id":   ruleID,
				"name": string(c.Action),
				"shortDescription": map[string]string{
					"text": c.Description,
				},
				"fullDescription": map[string]string{
					"text": c.HazardReason,
				},
				"help": map[string]string{
					"text": fmt.Sprintf("Risk: %s\nRemediation: %s", c.HazardReason, c.Remediation),
				},
			})
		}

		level := "warning"
		if c.Severity == diff.SeverityCritical {
			level = "error"
		} else if c.Severity == diff.SeverityWarning {
			level = "note"
		}

		results = append(results, map[string]any{
			"ruleId": ruleID,
			"level":  level,
			"message": map[string]string{
				"text": fmt.Sprintf("%s: %s (Remediation: %s)", c.Description, c.HazardReason, c.Remediation),
			},
			"locations": []map[string]any{
				{
					"physicalLocation": map[string]any{
						"artifactLocation": map[string]string{
							"uri": c.TableName,
						},
					},
				},
			},
		})
	}

	sarifDoc := map[string]any{
		"$schema": "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/master/Schemata/sarif-schema-2.1.0.json",
		"version": "2.1.0",
		"runs": []map[string]any{
			{
				"tool": map[string]any{
					"driver": map[string]any{
						"name":            "SchemaGuard",
						"version":         "1.0.0",
						"informationUri": "https://github.com/alexandrmotologa/schemaguard",
						"rules":           rules,
					},
				},
				"results": results,
			},
		},
	}

	bytes, err := json.MarshalIndent(sarifDoc, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
