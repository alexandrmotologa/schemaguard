# SchemaGuard: Master Implementation Plan

Declarative database schema drift auditor and automated zero-loss rollback generator for PostgreSQL and MySQL.

SchemaGuard compares live databases against declarative schemas or across environments (such as Staging vs Production), flags destructive data loss operations (`DROP COLUMN`, `DROP TABLE`), detects table-locking DDL rewrites, and synthesizes forward migration SQL alongside guaranteed reverse rollback scripts with lock timeouts.

---

## 1. System Architecture

```
+-----------------------------------------------------------------------------------+
|                                    SCHEMAGUARD                                    |
+-----------------------------------------+-----------------------------------------+
                                          |
        +---------------------------------+---------------------------------+
        |                                                                   |
+-------v-------------------------+                 +-----------------------v-------+
|    Catalog Inspection Engine    |                 |   Declarative Schema Parser   |
|  * PostgreSQL (pg_catalog)      |                 |  * SQL DDL (CREATE TABLE...)  |
|  * MySQL (information_schema)   |                 |  * Prisma & Drizzle Schemas   |
|  * Tables, Columns, Indexes, FK |                 |  * In-Memory Schema Model     |
+-------+-------------------------+                 +-----------------------+-------+
        |                                                                   |
        +---------------------------------+---------------------------------+
                                          |
                        +-----------------v-----------------+
                        |    AST Schema Diff Calculator     |
                        |  * Detects Added / Dropped Tables |
                        |  * Column Type Shifts & Nullable  |
                        |  * Index & Constraint Mismatches  |
                        +-----------------+-----------------+
                                          |
                        +-----------------v-----------------+
                        |   Destructive Safety Linter       |
                        |  * Flags DROP COLUMN / DROP TABLE |
                        |  * Detects Table-Locking Rewrites |
                        |  * Missing Default on NOT NULL    |
                        +-----------------+-----------------+
                                          |
                        +-----------------v-----------------+
                        |   Bidirectional SQL Synthesizer   |
                        |  * Forward Migration SQL          |
                        |  * Reversible Rollback SQL Script |
                        |  * Pre-Flight Safety Assertions   |
                        +-----------------+-----------------+
                                          |
                        +-----------------v-----------------+
                        |   Interactive Web Studio & CLI    |
                        |  * Visual ERD Color-Coded Diff    |
                        |  * Dry-Run Migration Simulator    |
                        |  * CI Gating Mode (Port 9650)     |
                        +-----------------------------------+
```

---

## 2. Directory Structure

```
schemaguard/
├── cmd/
│   └── schemaguard/
│       └── main.go               # CLI entrypoint with subcommands
├── internal/
│   ├── model/
│   │   ├── schema.go             # DatabaseSchema, Table, Column, Constraint, Index, Enum
│   │   └── types.go              # Standard normalized data types
│   ├── inspect/
│   │   ├── inspector.go          # Common Inspector interface
│   │   ├── postgres.go           # PostgreSQL catalog queries via pgx/v5
│   │   └── mysql.go              # MySQL 8.0 catalog queries via go-sql-driver/mysql
│   ├── parser/
│   │   ├── sql_ddl.go            # SQL DDL lexer and parser for CREATE TABLE statements
│   │   ├── prisma.go             # Prisma schema file parser
│   │   └── normalizer.go         # SQL type normalizer (int4 -> integer, varchar aliases)
│   ├── diff/
│   │   ├── diff.go               # AST schema diff calculator
│   │   ├── change_types.go       # Structural change classifications
│   │   └── safety_rules.go       # Safety linter (CRITICAL, HIGH_LOCK, WARNING, SAFE)
│   ├── synthesizer/
│   │   ├── forward_sql.go        # Forward migration generator with topological ordering
│   │   ├── rollback_sql.go       # Reversible rollback SQL generator
│   │   └── safety_wrappers.go    # Transaction wrappers and lock_timeout guards
│   ├── runner/
│   │   ├── dry_run.go            # Transactional dry-run simulator (BEGIN ... ROLLBACK)
│   │   └── apply.go              # Verified live migration runner
│   └── server/
│       ├── api.go                # REST API handlers for web studio
│       ├── demo_data.go          # Realistic built-in schemas for sandbox testing
│       └── static.go             # Embedded static frontend server
├── web/
│   ├── src/
│   │   ├── components/
│   │   │   ├── SchemaDiffView.tsx    # Side-by-side and unified schema diff
│   │   │   ├── ErdVisualizer.tsx     # Visual Entity-Relationship Diagram with diff badges
│   │   │   ├── SqlPreviewDrawer.tsx  # Dual Monaco editor for Forward vs Rollback SQL
│   │   │   ├── SafetyAuditAlerts.tsx # Detailed risk cards and zero-downtime remediation
│   │   │   ├── ConnectionForm.tsx    # Live DB and declarative file input selector
│   │   │   └── DryRunModal.tsx       # Live sandbox migration execution console
│   │   ├── hooks/
│   │   │   └── useSchemaState.ts     # State management and API client
│   │   ├── types/
│   │   │   └── schema.ts             # TypeScript definitions matching Go models
│   │   ├── App.tsx                   # Main Studio UI shell
│   │   ├── main.tsx
│   │   └── index.css                 # Tailwind CSS styles
│   ├── package.json
│   ├── vite.config.ts
│   └── tsconfig.json
├── docs/
│   ├── ARCHITECTURE.md           # Technical design and data flow
│   ├── SAFETY_RULES.md           # Linter rules and mitigation guides
│   └── CLI_REFERENCE.md          # CLI flags and CI/CD automation guides
├── go.mod
├── go.sum
├── LICENSE
└── README.md
```

---

## 3. Implementation Tasks & Subtasks

### Task 1: Repository Setup, Documentation, and Project Scaffold
- [x] Subtask 1.1: Initialize Git repository, `.gitignore`, and MIT `LICENSE`.
- [x] Subtask 1.2: Register `schemaguard` in `mtlg-site` and `mtlglabs-space` portfolio projects (Phase 1).
- [x] Subtask 1.3: Create GitHub public repository `alexandrmotologa/schemaguard` with About description and 12 targeted topics.
- [x] Subtask 1.4: Write humanized `README.md`, `docs/ARCHITECTURE.md`, `docs/SAFETY_RULES.md`, and `docs/CLI_REFERENCE.md`.
- [x] Subtask 1.5: Initialize Go module `github.com/alexandrmotologa/schemaguard` and install `pgx/v5`, `go-sql-driver/mysql`, and utility packages.

### Task 2: Core Domain Model & Type Normalizer
- [x] Subtask 2.1: Implement `internal/model/schema.go` defining `DatabaseSchema`, `Table`, `Column`, `PrimaryKey`, `ForeignKey`, `Index`, `Constraint`, and `Enum`.
- [x] Subtask 2.2: Implement `internal/parser/normalizer.go` to normalize engine-specific type aliases (e.g. `character varying(255)` -> `varchar(255)`, `int4` -> `integer`, `bool` -> `boolean`, `timestamp without time zone` -> `timestamp`).
- [x] Subtask 2.3: Unit test type normalizer against PostgreSQL and MySQL type variations.

### Task 3: Catalog Inspection Engine (PostgreSQL & MySQL)
- [x] Subtask 3.1: Implement `internal/inspect/inspector.go` common interface.
- [x] Subtask 3.2: Implement `internal/inspect/postgres.go` using `pgx/v5` to query `pg_class`, `pg_attribute`, `pg_type`, `pg_constraint`, `pg_index`, and `pg_indexes`.
- [x] Subtask 3.3: Implement `internal/inspect/mysql.go` using `go-sql-driver/mysql` to query `information_schema.tables`, `columns`, `table_constraints`, and `statistics`.
- [x] Subtask 3.4: Write unit tests with query mocking / fixture data for catalog inspection.

### Task 4: Declarative Schema Parsers (SQL DDL & Prisma)
- [x] Subtask 4.1: Implement `internal/parser/sql_ddl.go` to parse raw `CREATE TABLE`, `ALTER TABLE ADD CONSTRAINT`, `CREATE INDEX`, and `CREATE TYPE` statements into `DatabaseSchema`.
- [x] Subtask 4.2: Implement `internal/parser/prisma.go` to parse `schema.prisma` files (models, fields, attributes `@id`, `@unique`, `@default`, `@relation`, `@@index`) into `DatabaseSchema`.
- [x] Subtask 4.3: Write comprehensive tests validating DDL and Prisma parsers.

### Task 5: AST Schema Diff Calculator
- [x] Subtask 5.1: Implement `internal/diff/change_types.go` defining change actions (`ADD_TABLE`, `DROP_TABLE`, `ADD_COLUMN`, `DROP_COLUMN`, `ALTER_COLUMN_TYPE`, `SET_NOT_NULL`, `DROP_NOT_NULL`, `SET_DEFAULT`, `DROP_DEFAULT`, `ADD_INDEX`, `DROP_INDEX`, `ADD_FOREIGN_KEY`, `DROP_FOREIGN_KEY`, etc.).
- [x] Subtask 5.2: Implement `internal/diff/diff.go` to calculate structural deltas between two `DatabaseSchema` instances.
- [x] Subtask 5.3: Ensure deterministic sorting of changes to prevent diff jitter.
- [x] Subtask 5.4: Unit test schema diff with table additions, column drops, type changes, and index alterations.

### Task 6: Destructive Safety Linter
- [x] Subtask 6.1: Implement `internal/diff/safety_rules.go` to categorize risks:
  - `CRITICAL`: `DROP TABLE`, `DROP COLUMN` (Permanent data loss).
  - `HIGH_LOCK`: `ALTER COLUMN TYPE` requiring table rewrites, `ADD COLUMN NOT NULL` without default on non-empty tables, non-concurrent index creation.
  - `WARNING`: `DROP INDEX`, `DROP CONSTRAINT`, `DROP NOT NULL`.
  - `SAFE`: `ADD COLUMN` nullable or with constant default, `CREATE INDEX CONCURRENTLY`.
- [x] Subtask 6.2: Include remediation steps and zero-downtime migration recipes for every flagged rule.
- [x] Subtask 6.3: Unit test safety rules against various dangerous migration patterns.

### Task 7: Bidirectional SQL Synthesizer & Rollback Engine
- [x] Subtask 7.1: Implement `internal/synthesizer/forward_sql.go`:
  - Order statements topologically (create tables before dependent foreign keys).
  - Inject safe lock headers: `SET lock_timeout = '2s'; SET statement_timeout = '60s';`.
- [x] Subtask 7.2: Implement `internal/synthesizer/rollback_sql.go`:
  - Synthesize the exact mathematical inverse in reverse topological order.
  - Generate column drop for added columns, index drop for added indexes.
  - For dropped columns, generate restoration DDL with clear warnings that dropped data cannot be recovered by rollback alone.
- [x] Subtask 7.3: Implement `internal/synthesizer/safety_wrappers.go` for transactional wrapping (`BEGIN ... COMMIT`).
- [x] Subtask 7.4: Unit test forward and rollback SQL generation.

### Task 8: Migration Runner (Dry-Run Simulator & Apply)
- [x] Subtask 8.1: Implement `internal/runner/dry_run.go`:
  - Execute migration inside an isolated transaction (`BEGIN; ... ROLLBACK;`).
  - Capture execution time per statement.
  - Report exact error and line number if a statement fails.
- [x] Subtask 8.2: Implement `internal/runner/apply.go` for verified migration execution.
- [x] Subtask 8.3: Unit test dry-run execution logic.

### Task 9: REST API Server & Embedded Studio Backend
- [x] Subtask 9.1: Implement `internal/server/api.go` exposing:
  - `POST /api/diff`: Compare two schemas (Live DB, SQL file, Prisma, or built-in demo).
  - `POST /api/lint`: Run safety checks on a schema diff.
  - `POST /api/synthesize`: Generate Forward and Rollback SQL.
  - `POST /api/dry-run`: Execute dry-run against target database.
  - `GET /api/demos`: List built-in realistic migration scenarios.
  - `GET /api/health`: Health check endpoint.
- [x] Subtask 9.2: Implement `internal/server/demo_data.go` with 3 production-grade migration scenarios:
  1. E-commerce: Staging vs Production drift with dangerous `DROP COLUMN` and altered foreign key.
  2. SaaS Billing: Adding columns and indexes with table-locking warnings.
  3. Clean Sync: Fully compatible schema evolution.
- [x] Subtask 9.3: Implement `internal/server/static.go` with `//go:embed` for single-binary distribution.

### Task 10: Interactive Web Studio (React 19 + Monaco Editor + Tailwind CSS)
- [x] Subtask 10.1: Scaffold Vite + React 19 + TypeScript + Tailwind CSS in `web/`.
- [x] Subtask 10.2: Implement `ConnectionForm.tsx` supporting Live DB connection, SQL DDL upload/paste, Prisma upload/paste, and demo scenario picker.
- [x] Subtask 10.3: Implement `SchemaDiffView.tsx` with color-coded table and column diff (Added = Green, Modified = Amber, Removed = Red).
- [x] Subtask 10.4: Implement `SafetyAuditAlerts.tsx` listing flagged risks, severity chips, and actionable remediation steps.
- [x] Subtask 10.5: Implement `ErdVisualizer.tsx` displaying interactive entity-relationship diagram with highlighted changes.
- [x] Subtask 10.6: Implement `SqlPreviewDrawer.tsx` with Monaco Editor showing Forward SQL vs Rollback SQL with syntax highlighting, copy, and download.
- [x] Subtask 10.7: Implement `DryRunModal.tsx` showing live migration simulation logs, execution timings, and safety assertions.
- [x] Subtask 10.8: Connect web studio to backend API and build production bundle.

### Task 11: CLI Commands & CI/CD Integration
- [x] Subtask 11.1: Implement `cmd/schemaguard/main.go` with subcommands:
  - `schemaguard diff --from <src> --to <target> [--format=table|json|sql]`
  - `schemaguard check --from <src> --to <target> --fail-on-destructive [--fail-on-high-lock]`
  - `schemaguard rollback --from <src> --to <target> -o rollback.sql`
  - `schemaguard dry-run --from <src> --to <target>`
  - `schemaguard serve --port 9650`
  - `schemaguard parse --file <path>`
- [x] Subtask 11.2: Add GitHub Actions CI workflow example (`.github/workflows/ci.yml`) showing automated pull request schema drift checks.

### Task 12: Verification & Testing
- [x] Subtask 12.1: Run all Go unit and integration tests (`go test -v ./...`).
- [x] Subtask 12.2: Test CLI commands locally with sample SQL DDL and Prisma schemas.
- [x] Subtask 12.3: Verify web studio build and API functionality.
- [x] Subtask 12.4: Ensure 100% functional operation with zero placeholders or mocks.
