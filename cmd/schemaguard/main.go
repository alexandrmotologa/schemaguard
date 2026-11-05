package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexandrmotologa/schemaguard/internal/diff"
	"github.com/alexandrmotologa/schemaguard/internal/inspect"
	"github.com/alexandrmotologa/schemaguard/internal/model"
	"github.com/alexandrmotologa/schemaguard/internal/parser"
	"github.com/alexandrmotologa/schemaguard/internal/policy"
	"github.com/alexandrmotologa/schemaguard/internal/report"
	"github.com/alexandrmotologa/schemaguard/internal/runner"
	"github.com/alexandrmotologa/schemaguard/internal/server"
	"github.com/alexandrmotologa/schemaguard/internal/snapshot"
	"github.com/alexandrmotologa/schemaguard/internal/synthesizer"
)

const Version = "1.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "diff":
		handleDiffCmd(os.Args[2:])
	case "check":
		handleCheckCmd(os.Args[2:])
	case "rollback":
		handleRollbackCmd(os.Args[2:])
	case "dry-run":
		handleDryRunCmd(os.Args[2:])
	case "snapshot":
		handleSnapshotCmd(os.Args[2:])
	case "parse":
		handleParseCmd(os.Args[2:])
	case "serve":
		handleServeCmd(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("schemaguard version %s\n", Version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %q\nRun 'schemaguard help' for usage.\n", command)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`SchemaGuard %s - Declarative database schema drift auditor & rollback generator

Usage:
  schemaguard <command> [flags]

Commands:
  diff       Compare two schema sources (live DB, SQL DDL, Prisma, Drizzle, or snapshot)
  check      Audit schema drift against safety rules & policies (CI/CD gate)
  rollback   Generate reverse rollback SQL script from schema drift
  dry-run    Simulate migration execution in a transactional rollback sandbox
  snapshot   Export a schema into a portable versioned JSON snapshot
  parse      Parse a declarative schema file (SQL, Prisma, Drizzle) and print AST
  serve      Launch the interactive Web Studio and REST API
  version    Show version information

Flags for 'diff':
  --from <src>             Source connection string, file, or snapshot (required)
  --to <target>            Target connection string, file, or snapshot (required)
  --dialect <type>         SQL dialect: postgres (default) or mysql
  --format <fmt>           Output format: table (default), json, sql, or markdown
  --safe-rewrite           Synthesize zero-downtime expand & contract safe DDL

Flags for 'check':
  --from <src>             Source connection string or schema file
  --to <target>            Target connection string or schema file
  --config <path>          Path to .schemaguard.yaml policy configuration
  --fail-on-destructive    Exit with code 1 on CRITICAL data-loss changes
  --fail-on-high-lock      Exit with code 1 on HIGH_LOCK table-locking changes
  --format <fmt>           Output format: text (default), json, markdown, or sarif

Flags for 'snapshot':
  --from <src>             Source connection string or declarative schema file
  --output, -o <path>      Output file path for snapshot JSON

Flags for 'serve':
  --port <num>             Port to bind web server (default: 9650)
  --host <addr>            Host to bind web server (default: 127.0.0.1)

Examples:
  schemaguard diff --from ./schema_prod.sql --to ./schema_staging.sql --format markdown
  schemaguard diff --from ./schema.ts --to "postgres://..." --safe-rewrite --format sql
  schemaguard check --from "postgres://..." --to ./schema.prisma --fail-on-destructive
  schemaguard snapshot --from "postgres://..." -o baseline.json
  schemaguard serve --port 9650
`, Version)
}

func handleDiffCmd(args []string) {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	from := fs.String("from", "", "Source connection string or file path")
	to := fs.String("to", "", "Target connection string or file path")
	dialectStr := fs.String("dialect", "postgres", "Database dialect (postgres or mysql)")
	format := fs.String("format", "table", "Output format: table, json, sql, markdown")
	safeRewrite := fs.Bool("safe-rewrite", false, "Generate zero-downtime expand & contract safe DDL")
	_ = fs.Parse(args)

	if *from == "" || *to == "" {
		fmt.Fprintln(os.Stderr, "Error: both --from and --to are required.")
		fs.Usage()
		os.Exit(1)
	}

	dialect := model.Dialect(*dialectStr)
	ctx := context.Background()

	srcSchema, err := loadSchema(ctx, *from, dialect, "source")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading source: %v\n", err)
		os.Exit(1)
	}

	tgtSchema, err := loadSchema(ctx, *to, dialect, "target")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading target: %v\n", err)
		os.Exit(1)
	}

	d := diff.Compare(srcSchema, tgtSchema)
	opts := synthesizer.DefaultOptions(dialect)
	opts.SafeRewrite = *safeRewrite

	switch strings.ToLower(*format) {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(d)
	case "sql":
		sqlScript := synthesizer.GenerateForwardSQL(d, opts)
		fmt.Println(sqlScript)
	case "markdown", "md":
		forwardSQL := synthesizer.GenerateForwardSQL(d, opts)
		rollbackSQL := synthesizer.GenerateRollbackSQL(d, opts)
		fmt.Println(report.GenerateMarkdown(d, forwardSQL, rollbackSQL))
	default:
		printDiffTable(d)
	}
}

func handleCheckCmd(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	from := fs.String("from", "", "Source connection string or file path")
	to := fs.String("to", "", "Target connection string or file path")
	dialectStr := fs.String("dialect", "postgres", "Database dialect")
	configPath := fs.String("config", "", "Path to .schemaguard.yaml policy file")
	failDestructive := fs.Bool("fail-on-destructive", false, "Exit with code 1 if CRITICAL hazards exist")
	failHighLock := fs.Bool("fail-on-high-lock", false, "Exit with code 1 if HIGH_LOCK hazards exist")
	format := fs.String("format", "text", "Output format: text, json, markdown, sarif")
	_ = fs.Parse(args)

	if *from == "" || *to == "" {
		fmt.Fprintln(os.Stderr, "Error: both --from and --to are required.")
		os.Exit(1)
	}

	dialect := model.Dialect(*dialectStr)
	ctx := context.Background()

	srcSchema, err := loadSchema(ctx, *from, dialect, "source")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading source: %v\n", err)
		os.Exit(1)
	}

	tgtSchema, err := loadSchema(ctx, *to, dialect, "target")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading target: %v\n", err)
		os.Exit(1)
	}

	d := diff.Compare(srcSchema, tgtSchema)

	// Check policy if file or default exists
	policyCfg, _ := policy.LoadConfig(*configPath)
	policyResult := policy.Evaluate(d, policyCfg)

	switch strings.ToLower(*format) {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"diff":   d,
			"policy": policyResult,
		})
	case "sarif":
		sarifJSON, err := report.GenerateSARIF(d)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error generating SARIF: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(sarifJSON)
	case "markdown", "md":
		opts := synthesizer.DefaultOptions(dialect)
		forwardSQL := synthesizer.GenerateForwardSQL(d, opts)
		rollbackSQL := synthesizer.GenerateRollbackSQL(d, opts)
		fmt.Println(report.GenerateMarkdown(d, forwardSQL, rollbackSQL))
	default:
		printCheckReport(d)
		if len(policyResult.Violations) > 0 {
			fmt.Printf("\n[POLICY VIOLATIONS] %d violations of %s:\n", len(policyResult.Violations), *configPath)
			for _, v := range policyResult.Violations {
				fmt.Printf("  • %s\n", v.Message)
			}
		}
	}

	hasCritical := d.Stats.CriticalCount > 0
	hasHighLock := d.Stats.HighLockCount > 0

	if !policyResult.Passed {
		fmt.Fprintf(os.Stderr, "\n[GATE FAILED] Policy violations detected (%d errors). Migration rejected.\n", len(policyResult.Violations))
		os.Exit(1)
	}

	if *failDestructive && hasCritical {
		fmt.Fprintf(os.Stderr, "\n[GATE FAILED] %d CRITICAL data-loss changes detected. Migration rejected.\n", d.Stats.CriticalCount)
		os.Exit(1)
	}

	if *failHighLock && hasHighLock {
		fmt.Fprintf(os.Stderr, "\n[GATE FAILED] %d HIGH_LOCK table-locking operations detected. Migration rejected.\n", d.Stats.HighLockCount)
		os.Exit(1)
	}

	if strings.ToLower(*format) == "text" {
		fmt.Println("\n[GATE PASSED] Schema check completed successfully.")
	}
}

func handleRollbackCmd(args []string) {
	fs := flag.NewFlagSet("rollback", flag.ExitOnError)
	from := fs.String("from", "", "Source baseline connection string or file path")
	to := fs.String("to", "", "Target migrated connection string or file path")
	dialectStr := fs.String("dialect", "postgres", "Database dialect")
	outPath := fs.String("output", "", "Output file path (default stdout)")
	fs.StringVar(outPath, "o", "", "Output file path (shorthand)")
	safeRewrite := fs.Bool("safe-rewrite", false, "Generate zero-downtime safe DDL")
	_ = fs.Parse(args)

	if *from == "" || *to == "" {
		fmt.Fprintln(os.Stderr, "Error: both --from and --to are required.")
		os.Exit(1)
	}

	dialect := model.Dialect(*dialectStr)
	ctx := context.Background()

	srcSchema, err := loadSchema(ctx, *from, dialect, "source")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading source: %v\n", err)
		os.Exit(1)
	}

	tgtSchema, err := loadSchema(ctx, *to, dialect, "target")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading target: %v\n", err)
		os.Exit(1)
	}

	d := diff.Compare(srcSchema, tgtSchema)
	opts := synthesizer.DefaultOptions(dialect)
	opts.SafeRewrite = *safeRewrite
	rollbackSQL := synthesizer.GenerateRollbackSQL(d, opts)

	if *outPath != "" {
		if err := os.WriteFile(*outPath, []byte(rollbackSQL), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing rollback file %q: %v\n", *outPath, err)
			os.Exit(1)
		}
		fmt.Printf("Wrote rollback SQL to %s (%d bytes)\n", *outPath, len(rollbackSQL))
	} else {
		fmt.Println(rollbackSQL)
	}
}

func handleSnapshotCmd(args []string) {
	fs := flag.NewFlagSet("snapshot", flag.ExitOnError)
	from := fs.String("from", "", "Source connection string or schema file (required)")
	outPath := fs.String("output", "", "Output file path (default stdout)")
	fs.StringVar(outPath, "o", "", "Output file path (shorthand)")
	dialectStr := fs.String("dialect", "postgres", "Database dialect")
	_ = fs.Parse(args)

	if *from == "" {
		fmt.Fprintln(os.Stderr, "Error: --from is required.")
		os.Exit(1)
	}

	dialect := model.Dialect(*dialectStr)
	ctx := context.Background()

	s, err := loadSchema(ctx, *from, dialect, "snapshot")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading schema for snapshot: %v\n", err)
		os.Exit(1)
	}

	if *outPath != "" {
		if err := snapshot.SaveSnapshot(s, *outPath); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving snapshot to %s: %v\n", *outPath, err)
			os.Exit(1)
		}
		fmt.Printf("Snapshot saved successfully to %s (%d tables, %d enums)\n", *outPath, len(s.Tables), len(s.Enums))
	} else {
		snap, err := snapshot.CreateSnapshot(s)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating snapshot: %v\n", err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(snap)
	}
}

func handleDryRunCmd(args []string) {
	fs := flag.NewFlagSet("dry-run", flag.ExitOnError)
	from := fs.String("from", "", "Source schema or file path")
	to := fs.String("to", "", "Target live PostgreSQL database connection string")
	dialectStr := fs.String("dialect", "postgres", "Database dialect")
	_ = fs.Parse(args)

	if *from == "" || *to == "" {
		fmt.Fprintln(os.Stderr, "Error: both --from and --to are required.")
		os.Exit(1)
	}

	dialect := model.Dialect(*dialectStr)
	ctx := context.Background()

	// 1. Inspect live target database
	tgtSchema, err := loadSchema(ctx, *to, dialect, "target_db")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error inspecting target database: %v\n", err)
		os.Exit(1)
	}

	// 2. Load desired source schema
	desiredSchema, err := loadSchema(ctx, *from, dialect, "desired")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading desired schema: %v\n", err)
		os.Exit(1)
	}

	d := diff.Compare(tgtSchema, desiredSchema)
	opts := synthesizer.DefaultOptions(dialect)
	forwardSQL := synthesizer.GenerateForwardSQL(d, opts)

	fmt.Printf("Starting dry-run simulation against target database (%d statements)...\n", len(d.Changes))
	res, err := runner.ExecuteDryRunPostgres(ctx, *to, forwardSQL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Dry-run failed: %v\n", err)
		os.Exit(1)
	}

	for _, stmt := range res.Statements {
		if stmt.Status == "SUCCESS" {
			fmt.Printf("  [PASS] %-60s (%.2fms)\n", truncate(stmt.SQL, 60), stmt.DurationMs)
		} else {
			fmt.Printf("  [FAIL] %-60s (%.2fms) - %s\n", truncate(stmt.SQL, 60), stmt.DurationMs, stmt.Error)
		}
	}

	if res.Success {
		fmt.Printf("\nSUCCESS: Dry run verified in %.2fms. Transaction safely rolled back. No changes committed.\n", res.TotalDurationMs)
	} else {
		fmt.Fprintf(os.Stderr, "\nFAILURE: Dry run caught errors: %s. Transaction safely rolled back.\n", res.ErrorMessage)
		os.Exit(1)
	}
}

func handleParseCmd(args []string) {
	fs := flag.NewFlagSet("parse", flag.ExitOnError)
	filePath := fs.String("file", "", "Path to SQL, Prisma, or Drizzle schema file")
	dialectStr := fs.String("dialect", "postgres", "Database dialect")
	_ = fs.Parse(args)

	if *filePath == "" {
		fmt.Fprintln(os.Stderr, "Error: --file is required.")
		os.Exit(1)
	}

	data, err := os.ReadFile(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	dialect := model.Dialect(*dialectStr)
	var s *model.DatabaseSchema
	ext := strings.ToLower(filepath.Ext(*filePath))

	if ext == ".prisma" {
		s, err = parser.ParsePrisma(string(data))
	} else if ext == ".ts" || ext == ".js" {
		s, err = parser.ParseDrizzle(string(data))
	} else {
		s, err = parser.ParseSQLDDL(string(data), dialect)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing file: %v\n", err)
		os.Exit(1)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(s)
}

func handleServeCmd(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.Int("port", 9650, "Port for web studio")
	host := fs.String("host", "127.0.0.1", "Host interface to listen on")
	_ = fs.Parse(args)

	staticSrv := server.NewStaticServer(nil)
	router := server.NewRouter(staticSrv)

	addr := fmt.Sprintf("%s:%d", *host, *port)
	fmt.Printf("\n  SchemaGuard Studio running at: http://%s\n", addr)
	fmt.Printf("  Press Ctrl+C to stop.\n\n")

	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

func loadSchema(ctx context.Context, input string, dialect model.Dialect, label string) (*model.DatabaseSchema, error) {
	input = strings.TrimSpace(input)

	// Check if live DB connection string
	if strings.HasPrefix(input, "postgres://") || strings.HasPrefix(input, "postgresql://") ||
		strings.HasPrefix(input, "mysql://") || strings.Contains(input, "@tcp(") {
		cfg := inspect.Config{ConnectionString: input}
		inspector, err := inspect.NewInspector(cfg)
		if err != nil {
			return nil, err
		}
		defer inspector.Close()
		s, err := inspector.Inspect(ctx)
		if err != nil {
			return nil, err
		}
		s.Name = label + " (live DB)"
		return s, nil
	}

	// Check if built-in demo scenario
	for _, demo := range server.GetDemoScenarios() {
		if demo.ID == input {
			src, tgt, err := server.LoadScenarioSchemas(demo)
			if err != nil {
				return nil, err
			}
			if label == "source" {
				return src, nil
			}
			return tgt, nil
		}
	}

	// Check if file on disk
	if info, err := os.Stat(input); err == nil && !info.IsDir() {
		data, err := os.ReadFile(input)
		if err != nil {
			return nil, fmt.Errorf("reading file %s: %w", input, err)
		}
		ext := strings.ToLower(filepath.Ext(input))
		if ext == ".prisma" {
			s, err := parser.ParsePrisma(string(data))
			if err != nil {
				return nil, err
			}
			s.Name = filepath.Base(input)
			return s, nil
		}
		if ext == ".ts" || ext == ".js" {
			s, err := parser.ParseDrizzle(string(data))
			if err != nil {
				return nil, err
			}
			s.Name = filepath.Base(input)
			return s, nil
		}
		if ext == ".json" {
			if s, err := snapshot.ParseSnapshot(data); err == nil {
				s.Name = filepath.Base(input)
				return s, nil
			}
		}

		s, err := parser.ParseSQLDDL(string(data), dialect)
		if err != nil {
			return nil, err
		}
		s.Name = filepath.Base(input)
		return s, nil
	}

	// Treat raw input as SQL DDL
	s, err := parser.ParseSQLDDL(input, dialect)
	if err != nil {
		return nil, fmt.Errorf("parsing input DDL: %w", err)
	}
	s.Name = label
	return s, nil
}

func printDiffTable(d *diff.SchemaDiff) {
	fmt.Printf("Schema Diff: %s -> %s\n", d.SourceName, d.TargetName)
	fmt.Printf("Total Changes: %d (Critical: %d, High Lock: %d, Warning: %d, Safe: %d)\n\n",
		d.Stats.TotalChanges, d.Stats.CriticalCount, d.Stats.HighLockCount, d.Stats.WarningCount, d.Stats.SafeCount)

	if len(d.Changes) == 0 {
		fmt.Println("No schema differences detected. Schemas are in sync.")
		return
	}

	fmt.Printf("%-11s | %-20s | %-30s | %s\n", "SEVERITY", "ACTION", "TARGET", "DESCRIPTION")
	fmt.Println(strings.Repeat("-", 100))

	for _, c := range d.Changes {
		targetObj := c.TableName
		if c.ColumnName != "" {
			targetObj = fmt.Sprintf("%s.%s", c.TableName, c.ColumnName)
		} else if c.IndexName != "" {
			targetObj = fmt.Sprintf("%s (%s)", c.TableName, c.IndexName)
		} else if c.EnumName != "" {
			targetObj = c.EnumName
		}
		fmt.Printf("%-11s | %-20s | %-30s | %s\n", c.Severity, c.Action, truncate(targetObj, 30), c.Description)
	}
}

func printCheckReport(d *diff.SchemaDiff) {
	fmt.Printf("SchemaGuard Safety Audit Report\n")
	fmt.Printf("Sources: %s vs %s\n", d.SourceName, d.TargetName)
	fmt.Println(strings.Repeat("=", 80))

	if len(d.Changes) == 0 {
		fmt.Println("Clean: No schema drift found.")
		return
	}

	for _, c := range d.Changes {
		if c.Severity == diff.SeverityCritical {
			fmt.Printf("\n[CRITICAL HAZARD] %s\n", c.Description)
			fmt.Printf("  Risk: %s\n", c.HazardReason)
			fmt.Printf("  Remediation: %s\n", c.Remediation)
		} else if c.Severity == diff.SeverityHighLock {
			fmt.Printf("\n[HIGH LOCK HAZARD] %s\n", c.Description)
			fmt.Printf("  Risk: %s\n", c.HazardReason)
			fmt.Printf("  Remediation: %s\n", c.Remediation)
		} else if c.Severity == diff.SeverityWarning {
			fmt.Printf("\n[WARNING] %s\n", c.Description)
			fmt.Printf("  Risk: %s\n", c.HazardReason)
			if c.Remediation != "" {
				fmt.Printf("  Remediation: %s\n", c.Remediation)
			}
		}
	}

	fmt.Println("\n" + strings.Repeat("-", 80))
	fmt.Printf("Summary: %d changes | %d Critical | %d High Lock | %d Warning | %d Safe\n",
		d.Stats.TotalChanges, d.Stats.CriticalCount, d.Stats.HighLockCount, d.Stats.WarningCount, d.Stats.SafeCount)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
