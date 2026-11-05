package report

import (
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
)

// GenerateMarkdown creates a GitHub-flavored markdown report suitable for pull request comments.
func GenerateMarkdown(d *diff.SchemaDiff, forwardSQL, rollbackSQL string) string {
	var sb strings.Builder

	sb.WriteString("## SchemaGuard Drift Audit & Safety Report\n\n")
	sb.WriteString(fmt.Sprintf("**Source:** `%s` &nbsp;→&nbsp; **Target:** `%s`\n\n", d.SourceName, d.TargetName))

	// Status badge indicator
	if d.Stats.CriticalCount > 0 {
		sb.WriteString("> **Action Required:** CRITICAL data-loss operations detected. Review safeguards before applying.\n\n")
	} else if d.Stats.HighLockCount > 0 {
		sb.WriteString("> **Notice:** Table-locking DDL operations detected. Consider using safe expand & contract rewriting.\n\n")
	} else {
		sb.WriteString("> **Status:** All planned changes are zero-downtime compatible.\n\n")
	}

	// Metrics table
	sb.WriteString("### Summary Metrics\n\n")
	sb.WriteString("| Total Changes | Critical Data Loss | High Lock Hazards | Warnings | Safe Evolutions |\n")
	sb.WriteString("|:---:|:---:|:---:|:---:|:---:|\n")
	sb.WriteString(fmt.Sprintf("| **%d** | %s %d | %s %d | %s %d | %s %d |\n\n",
		d.Stats.TotalChanges,
		statusEmoji(d.Stats.CriticalCount, "🔴"), d.Stats.CriticalCount,
		statusEmoji(d.Stats.HighLockCount, "🟠"), d.Stats.HighLockCount,
		statusEmoji(d.Stats.WarningCount, "🟡"), d.Stats.WarningCount,
		statusEmoji(d.Stats.SafeCount, "🟢"), d.Stats.SafeCount,
	))

	// Detailed changes table
	if len(d.Changes) > 0 {
		sb.WriteString("### Detected Schema Changes\n\n")
		sb.WriteString("| Severity | Action | Target Object | Description | Impact & Remediation |\n")
		sb.WriteString("|:---|:---|:---|:---|:---|\n")

		for _, c := range d.Changes {
			target := c.TableName
			if c.ColumnName != "" {
				target = fmt.Sprintf("`%s.%s`", c.TableName, c.ColumnName)
			} else if c.IndexName != "" {
				target = fmt.Sprintf("`%s` (%s)", c.TableName, c.IndexName)
			} else if c.EnumName != "" {
				target = fmt.Sprintf("`%s`", c.EnumName)
			}

			remedy := c.HazardReason
			if c.Remediation != "" {
				remedy += "<br/>*Remediation:* " + c.Remediation
			}

			sb.WriteString(fmt.Sprintf("| %s **%s** | `%s` | %s | %s | %s |\n",
				severityIcon(c.Severity), c.Severity, c.Action, target, c.Description, remedy))
		}
		sb.WriteString("\n")
	}

	// Collapsible Forward SQL
	if forwardSQL != "" {
		sb.WriteString("<details>\n<summary><b>View Forward Migration SQL</b></summary>\n\n")
		sb.WriteString("```sql\n")
		sb.WriteString(forwardSQL)
		sb.WriteString("\n```\n</details>\n\n")
	}

	// Collapsible Rollback SQL
	if rollbackSQL != "" {
		sb.WriteString("<details>\n<summary><b>View Guaranteed Rollback SQL</b></summary>\n\n")
		sb.WriteString("```sql\n")
		sb.WriteString(rollbackSQL)
		sb.WriteString("\n```\n</details>\n\n")
	}

	return sb.String()
}

func severityIcon(s diff.SafetySeverity) string {
	switch s {
	case diff.SeverityCritical:
		return "🔴"
	case diff.SeverityHighLock:
		return "🟠"
	case diff.SeverityWarning:
		return "🟡"
	default:
		return "🟢"
	}
}

func statusEmoji(count int, activeEmoji string) string {
	if count > 0 {
		return activeEmoji
	}
	return "⚪"
}
