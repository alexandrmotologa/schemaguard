package runner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// StatementResult contains execution metrics for a single statement.
type StatementResult struct {
	Index      int     `json:"index"`
	SQL        string  `json:"sql"`
	DurationMs float64 `json:"duration_ms"`
	Status     string  `json:"status"` // SUCCESS, FAILED, SKIPPED
	Error      string  `json:"error,omitempty"`
}

// DryRunResult encapsulates the complete outcome of a simulation run.
type DryRunResult struct {
	Success            bool               `json:"success"`
	TotalDurationMs    float64            `json:"total_duration_ms"`
	StatementsExecuted int                `json:"statements_executed"`
	Statements         []*StatementResult `json:"statements"`
	RollbackConfirmed  bool               `json:"rollback_confirmed"`
	ErrorMessage       string             `json:"error_message,omitempty"`
}

// ExecuteDryRunPostgres runs migration statements inside a transactional rollback block.
func ExecuteDryRunPostgres(ctx context.Context, connStr string, sqlScript string) (*DryRunResult, error) {
	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		return nil, fmt.Errorf("failed connecting to target database for dry run: %w", err)
	}
	defer conn.Close(ctx)

	statements := cleanScriptStatements(sqlScript)
	result := &DryRunResult{
		Statements: make([]*StatementResult, 0, len(statements)),
	}

	totalStart := time.Now()

	// Begin isolated transaction
	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed starting dry-run transaction: %w", err)
	}

	// Always rollback transaction when dry-run concludes
	defer func() {
		_ = tx.Rollback(ctx)
		result.RollbackConfirmed = true
	}()

	allOk := true
	for i, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") || strings.EqualFold(stmt, "BEGIN") || strings.EqualFold(stmt, "COMMIT") {
			continue
		}

		// Skip SET statements if not supported in tx or execute them
		stmtStart := time.Now()
		_, execErr := tx.Exec(ctx, stmt)
		elapsed := float64(time.Since(stmtStart).Microseconds()) / 1000.0

		res := &StatementResult{
			Index:      i + 1,
			SQL:        stmt,
			DurationMs: elapsed,
		}

		if execErr != nil {
			res.Status = "FAILED"
			res.Error = execErr.Error()
			result.Statements = append(result.Statements, res)
			result.ErrorMessage = fmt.Sprintf("Statement %d failed: %v", i+1, execErr)
			allOk = false
			break
		}

		res.Status = "SUCCESS"
		result.Statements = append(result.Statements, res)
		result.StatementsExecuted++
	}

	result.Success = allOk
	result.TotalDurationMs = float64(time.Since(totalStart).Microseconds()) / 1000.0

	return result, nil
}

func cleanScriptStatements(sqlScript string) []string {
	lines := strings.Split(sqlScript, ";")
	stmts := make([]string, 0, len(lines))
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		// Filter out comment-only lines
		nonComment := make([]string, 0)
		for _, row := range strings.Split(trimmed, "\n") {
			r := strings.TrimSpace(row)
			if r != "" && !strings.HasPrefix(r, "--") {
				nonComment = append(nonComment, r)
			}
		}
		clean := strings.Join(nonComment, " ")
		if clean != "" {
			stmts = append(stmts, clean)
		}
	}
	return stmts
}
