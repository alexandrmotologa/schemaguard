package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
	"github.com/alexandrmotologa/schemaguard/internal/inspect"
	"github.com/alexandrmotologa/schemaguard/internal/model"
	"github.com/alexandrmotologa/schemaguard/internal/parser"
	"github.com/alexandrmotologa/schemaguard/internal/runner"
	"github.com/alexandrmotologa/schemaguard/internal/synthesizer"
)

// DiffRequest defines the payload for comparing schemas.
type DiffRequest struct {
	SourceKind  string        `json:"source_kind"`  // "sql", "prisma", "live", "demo"
	SourceValue string        `json:"source_value"` // connection string, raw text, or demo id
	TargetKind  string        `json:"target_kind"`
	TargetValue string        `json:"target_value"`
	Dialect     model.Dialect `json:"dialect"` // "postgres", "mysql"
}

// DiffResponse encapsulates complete diff, SQL scripts, and schema representations.
type DiffResponse struct {
	Diff         *diff.SchemaDiff      `json:"diff"`
	ForwardSQL   string                `json:"forward_sql"`
	SafeSQL      string                `json:"safe_sql"`
	RollbackSQL  string                `json:"rollback_sql"`
	SourceSchema *model.DatabaseSchema `json:"source_schema"`
	TargetSchema *model.DatabaseSchema `json:"target_schema"`
	Error        string                `json:"error,omitempty"`
}

// DryRunRequest defines parameters to simulate migration execution.
type DryRunRequest struct {
	ConnectionString string `json:"connection_string"`
	SQLScript        string `json:"sql_script"`
}

// NewRouter sets up API routing.
func NewRouter(staticHandler http.Handler) http.Handler {
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("GET /api/health", handleHealth)
	mux.HandleFunc("GET /api/demos", handleDemos)
	mux.HandleFunc("POST /api/diff", handleDiff)
	mux.HandleFunc("POST /api/dry-run", handleDryRun)
	mux.HandleFunc("POST /api/apply", handleApply)

	// Wrap with CORS & Logging
	apiHandler := corsMiddleware(mux)

	// If staticHandler provided, serve frontend on all unmatched routes
	if staticHandler != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				apiHandler.ServeHTTP(w, r)
			} else {
				staticHandler.ServeHTTP(w, r)
			}
		})
	}

	return apiHandler
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "schemaguard",
		"version": "1.0.0",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func handleDemos(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, GetDemoScenarios())
}

func handleDiff(w http.ResponseWriter, r *http.Request) {
	var req DiffRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body: " + err.Error()})
		return
	}

	dialect := req.Dialect
	if dialect == "" {
		dialect = model.DialectPostgres
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	source, err := resolveSchema(ctx, req.SourceKind, req.SourceValue, dialect, "source")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed resolving source schema: " + err.Error()})
		return
	}

	target, err := resolveSchema(ctx, req.TargetKind, req.TargetValue, dialect, "target")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed resolving target schema: " + err.Error()})
		return
	}

	d := diff.Compare(source, target)
	opts := synthesizer.DefaultOptions(dialect)
	forwardSQL := synthesizer.GenerateForwardSQL(d, opts)
	rollbackSQL := synthesizer.GenerateRollbackSQL(d, opts)

	optsSafe := synthesizer.DefaultOptions(dialect)
	optsSafe.SafeRewrite = true
	safeSQL := synthesizer.GenerateForwardSQL(d, optsSafe)

	resp := DiffResponse{
		Diff:         d,
		ForwardSQL:   forwardSQL,
		SafeSQL:      safeSQL,
		RollbackSQL:  rollbackSQL,
		SourceSchema: source,
		TargetSchema: target,
	}

	writeJSON(w, http.StatusOK, resp)
}

func handleDryRun(w http.ResponseWriter, r *http.Request) {
	var req DryRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body: " + err.Error()})
		return
	}

	if req.ConnectionString == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "connection_string is required for dry-run"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()

	result, err := runner.ExecuteDryRunPostgres(ctx, req.ConnectionString, req.SQLScript)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func handleApply(w http.ResponseWriter, r *http.Request) {
	var req DryRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body: " + err.Error()})
		return
	}

	if req.ConnectionString == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "connection_string is required for migration apply"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	result, err := runner.ApplyMigrationPostgres(ctx, req.ConnectionString, req.SQLScript)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func resolveSchema(ctx context.Context, kind, value string, dialect model.Dialect, label string) (*model.DatabaseSchema, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	value = strings.TrimSpace(value)

	switch kind {
	case "demo":
		for _, s := range GetDemoScenarios() {
			if s.ID == value {
				src, tgt, err := LoadScenarioSchemas(s)
				if err != nil {
					return nil, err
				}
				if label == "source" {
					return src, nil
				}
				return tgt, nil
			}
		}
		return nil, fmt.Errorf("demo scenario %q not found", value)

	case "sql":
		s, err := parser.ParseSQLDDL(value, dialect)
		if err != nil {
			return nil, err
		}
		s.Name = label
		return s, nil

	case "prisma":
		s, err := parser.ParsePrisma(value)
		if err != nil {
			return nil, err
		}
		s.Name = label
		return s, nil

	case "drizzle":
		s, err := parser.ParseDrizzle(value)
		if err != nil {
			return nil, err
		}
		s.Name = label
		return s, nil

	case "live":
		cfg := inspect.Config{ConnectionString: value}
		inspector, err := inspect.NewInspector(cfg)
		if err != nil {
			return nil, err
		}
		defer inspector.Close()

		s, err := inspector.Inspect(ctx)
		if err != nil {
			return nil, err
		}
		s.Name = label + " (live)"
		return s, nil

	default:
		// Default to attempting SQL parsing
		s, err := parser.ParseSQLDDL(value, dialect)
		if err != nil {
			return nil, fmt.Errorf("unsupported schema kind %q: %w", kind, err)
		}
		s.Name = label
		return s, nil
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
