package runner

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ApplyResult encapsulates the outcome of a live migration apply.
type ApplyResult struct {
	Success            bool               `json:"success"`
	TotalDurationMs    float64            `json:"total_duration_ms"`
	StatementsExecuted int                `json:"statements_executed"`
	Statements         []*StatementResult `json:"statements"`
	ErrorMessage       string             `json:"error_message,omitempty"`
}

// ApplyMigrationPostgres executes forward migration statements against a PostgreSQL database inside a transaction.
func ApplyMigrationPostgres(ctx context.Context, connStr string, sqlScript string) (*ApplyResult, error) {
	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		return nil, fmt.Errorf("failed connecting to target database: %w", err)
	}
	defer conn.Close(ctx)

	statements := cleanScriptStatements(sqlScript)
	result := &ApplyResult{
		Statements: make([]*StatementResult, 0, len(statements)),
	}

	totalStart := time.Now()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed starting migration transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	for i, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") || strings.EqualFold(stmt, "BEGIN") || strings.EqualFold(stmt, "COMMIT") {
			continue
		}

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
			result.ErrorMessage = fmt.Sprintf("Migration aborted at statement %d: %v", i+1, execErr)
			result.Success = false
			return result, nil
		}

		res.Status = "SUCCESS"
		result.Statements = append(result.Statements, res)
		result.StatementsExecuted++
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed committing migration transaction: %w", err)
	}

	result.Success = true
	result.TotalDurationMs = float64(time.Since(totalStart).Microseconds()) / 1000.0
	return result, nil
}
