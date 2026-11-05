# SchemaGuard CLI Reference

The `schemaguard` command-line utility provides tools for auditing schema drift, gating CI/CD pipelines, generating reversible rollback scripts, running transactional dry runs, and serving the embedded web studio.

---

## Global Commands & Flags

```bash
schemaguard [command] [flags]
```

### Subcommands

| Command | Description |
|---|---|
| `diff` | Compute structural difference between two schema sources. |
| `check` | Audit schema differences for safety violations and exit non-zero on failure. |
| `rollback` | Generate an inverted rollback SQL script from a schema diff. |
| `snapshot` | Dump normalized schema structure to a portable JSON baseline file. |
| `dry-run` | Simulate migration execution on a target database using transaction rollback. |
| `serve` | Start the local web studio and HTTP REST API. |
| `parse` | Parse a declarative SQL, Prisma, Drizzle, or snapshot file. |
| `version` | Print SchemaGuard version and build details. |

---

## 1. `schemaguard diff`

Compares a source schema to a target schema and displays differences.

```bash
schemaguard diff --from <source> --to <target> [flags]
```

### Flags

- `--from <string>`: Source connection string or file path (`.sql`, `.prisma`, `.ts`, `.json`) (required).
- `--to <string>`: Target connection string or file path (required).
- `--format <table|json|sql|markdown>`: Output format (default: `table`).
- `--safe-rewrite`: Rewrite table-locking DDL into zero-downtime expand-and-contract templates.
- `--dialect <postgres|mysql>`: Dialect to assume when parsing SQL files (default: auto-detected).

### Examples

```bash
# Compare staging database with production database
schemaguard diff \
  --from "postgres://postgres:secret@localhost:5432/staging" \
  --to "postgres://postgres:secret@localhost:5432/prod"

# Compare a declarative schema file with a live database
schemaguard diff \
  --from "./db/schema.sql" \
  --to "postgres://postgres:secret@localhost:5432/prod" \
  --format json
```

---

## 2. `schemaguard check`

Runs the safety linter against the diff between two schemas.

```bash
schemaguard check --from <source> --to <target> [flags]
```

### Flags

- `--from <string>`: Source connection string or file path.
- `--to <string>`: Target connection string or file path.
- `--fail-on-destructive`: Exit with code 1 if any `CRITICAL` risk is detected (`DROP TABLE`, `DROP COLUMN`).
- `--fail-on-high-lock`: Exit with code 1 if any `HIGH_LOCK` risk is detected (table-locking rewrites).
- `--config <path>`: Path to `.schemaguard.yaml` policy configuration file.
- `--format <text|json|sarif>`: Output format (default: `text`). Use `sarif` for GitHub Code Scanning tab integration.

---

## 3. `schemaguard snapshot`

Exports a normalized database schema definition to a standalone JSON snapshot file with cryptographic checksums.

```bash
schemaguard snapshot --from <source> --output <filename.json> [flags]
```

### Flags

- `--from <string>`: Source connection string or declarative file (`.sql`, `.prisma`, `.ts`).
- `--output, -o <path>`: Destination path for JSON snapshot file (default: `stdout`).
- `--dialect <postgres|mysql>`: Dialect to assume when parsing SQL files (default: auto-detected).

### Example

```bash
# Capture production baseline without storing credentials in repository
schemaguard snapshot \
  --from "postgres://postgres:secret@prod-db:5432/app" \
  --output ./baselines/prod_latest.json
```

### GitHub Actions Integration Example

```yaml
name: Schema Safety Gate

on:
  pull_request:
    paths:
      - 'migrations/**'
      - 'schema.prisma'
      - 'schema.sql'

jobs:
  schema-gate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.23'

      - name: Build SchemaGuard
        run: go build -o /tmp/schemaguard ./cmd/schemaguard

      - name: Check for Unsafe Migrations
        run: |
          /tmp/schemaguard check \
            --from ./migrations/baseline.sql \
            --to ./schema.sql \
            --fail-on-destructive \
            --fail-on-high-lock
```

---

## 3. `schemaguard rollback`

Generates an inverted SQL script to undo the changes between two schemas.

```bash
schemaguard rollback --from <source> --to <target> [flags]
```

### Flags

- `--from <string>`: Baseline schema source or file.
- `--to <string>`: Updated schema source or file.
- `--output, -o <path>`: Destination path for the rollback SQL file (default: stdout).
- `--dialect <postgres|mysql>`: Database dialect (default: auto-detected).

---

## 4. `schemaguard dry-run`

Executes the synthesized forward migration on the target database inside a `BEGIN; ... ROLLBACK;` transaction.

```bash
schemaguard dry-run --from <source> --to <target_db> [flags]
```

### Flags

- `--from <string>`: Source schema or declarative file.
- `--to <string>`: Target live database connection string.

---

## 5. `schemaguard serve`

Launches the interactive web studio and REST API.

```bash
schemaguard serve [flags]
```

### Flags

- `--port, -p <number>`: Port number to bind to (default: `9650`).
- `--host <string>`: Host address to bind to (default: `127.0.0.1`).
