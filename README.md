<p align="center">
  <img src="docs/images/logo.png?raw=true" alt="SchemaGuard Logo" width="130" style="border-radius: 24px;" />
</p>

<h1 align="center">SchemaGuard</h1>

<p align="center">
  <a href="https://github.com/alexandrmotologa/schemaguard/actions"><img src="https://img.shields.io/github/actions/workflow/status/alexandrmotologa/schemaguard/ci.yml?branch=main&style=flat-square&label=CI" alt="Build Status" /></a>
  <img src="https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.23+" />
  <img src="https://img.shields.io/badge/React-19-61DAFB?style=flat-square&logo=react&logoColor=black" alt="React 19" />
  <img src="https://img.shields.io/badge/Tailwind-CSS%20v4-38B2AC?style=flat-square&logo=tailwind-css&logoColor=white" alt="Tailwind CSS" />
  <img src="https://img.shields.io/badge/SARIF-2.1.0-blue?style=flat-square" alt="SARIF 2.1.0" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green?style=flat-square" alt="License: MIT" /></a>
</p>

<p align="center">
  Declarative database schema drift auditor, zero-downtime safe migration rewriter, and automated rollback generator for PostgreSQL and MySQL.
</p>

<p align="center">
  <img src="docs/images/schemaguard_demo.gif?raw=true" alt="SchemaGuard Interactive Demo" width="100%" style="border-radius: 12px; border: 1px solid #1e293b;" />
</p>

---

## Overview

SchemaGuard inspects live databases, raw SQL DDL files, Prisma schemas, and Drizzle ORM definitions. It computes structural diffs between environments, flags destructive data loss statements and table-locking DDL operations, and generates paired forward migration and reverse rollback SQL scripts with safety timeouts.

---

## Visual Tour

### 1. Schema Diff & Drift Detection
Inspect added, modified, and dropped tables with side-by-side type and constraint comparisons.

<p align="center">
  <img src="docs/images/schemaguard_overview.png?raw=true" alt="SchemaGuard Diff Overview" width="100%" style="border-radius: 10px; border: 1px solid #1e293b;" />
</p>

### 2. Safety Audit & Remediation Recipes
Classifies risks into CRITICAL data loss, HIGH_LOCK hazards, and missing foreign key indexes, providing concrete zero-downtime recipes.

<p align="center">
  <img src="docs/images/schemaguard_safety_audit.png?raw=true" alt="SchemaGuard Safety Audit" width="100%" style="border-radius: 10px; border: 1px solid #1e293b;" />
</p>

### 3. Interactive Visual ERD
Explore entity relationships, foreign key dependencies, and drift states across schemas with real-time table filtering.

<p align="center">
  <img src="docs/images/schemaguard_erd.png?raw=true" alt="SchemaGuard Visual ERD" width="100%" style="border-radius: 10px; border: 1px solid #1e293b;" />
</p>

### 4. Zero-Downtime Safe DDL Synthesizer (Monaco Editor)
Rewrites locking `ALTER COLUMN TYPE` operations into 3-phase Expand and Contract patterns with copy and download utilities.

<p align="center">
  <img src="docs/images/schemaguard_sql.png?raw=true" alt="SchemaGuard SQL Synthesizer" width="100%" style="border-radius: 10px; border: 1px solid #1e293b;" />
</p>

### 5. Transactional Dry-Run Sandbox & Mobile Adaptation
Execute migrations inside an isolated transaction with statement timing benchmarking and guaranteed rollback. Fully responsive on mobile viewports.

<table>
  <tr>
    <td width="70%" valign="top">
      <img src="docs/images/schemaguard_dryrun.png?raw=true" alt="Transactional Dry-Run Sandbox" style="border-radius: 10px; border: 1px solid #1e293b;" />
    </td>
    <td width="30%" valign="top">
      <img src="docs/images/schemaguard_mobile.png?raw=true" alt="SchemaGuard Mobile Viewport" style="border-radius: 10px; border: 1px solid #1e293b;" />
    </td>
  </tr>
</table>

---

## Capabilities

- **Live and Declarative Diffing**: Compare live databases (PostgreSQL, MySQL), raw SQL DDL files, Prisma schemas (`schema.prisma`), and Drizzle ORM definitions (`schema.ts`).
- **Destructive Operation Detection**: Flags operations that destroy data, including `DROP TABLE` and `DROP COLUMN`.
- **Locking Hazard Analysis**: Identifies DDL statements that acquire `ACCESS EXCLUSIVE` table locks or require full table rewrites, such as type alterations or adding non-null columns without defaults.
- **Missing Foreign Key Index Auditing**: Automatically catches foreign key constraints lacking supporting indexes on child tables, preventing table locks during parent updates and deletes.
- **Zero-Downtime Safe Rewriter**: Transforms locking statements into zero-downtime 3-phase Expand & Contract migration patterns (`--safe-rewrite`).
- **Paired Forward and Rollback Generation**: Produces the forward migration SQL alongside the inverted rollback SQL script with statement and lock timeouts.
- **Dry-Run Simulation**: Runs migrations inside an isolated transaction (`BEGIN ... ROLLBACK`) on the target database to verify syntax, constraints, and execution time without persisting changes.
- **Schema Snapshots**: Dumps normalized schemas to versioned JSON baseline files (`schemaguard snapshot`) for offline drift audits without live credentials.
- **Policy Engine & CI/CD Reports**: Configurable rules via `.schemaguard.yaml`, with native GitHub PR Markdown summaries (`--format=markdown`) and standard SARIF 2.1.0 output (`--format=sarif`) for GitHub Code Scanning.
- **Web Studio & CLI**: Includes an embedded React 19 web interface with visual schema diffs, entity-relationship diagrams, Monaco SQL editors, and a CLI designed for CI/CD gating.

---

## Installation

### Prerequisites

- Go 1.23 or later (for compiling from source)
- Node.js 20 or later (for developing the web studio frontend)

### Build from Source

```bash
git clone https://github.com/alexandrmotologa/schemaguard.git
cd schemaguard
go build -o bin/schemaguard ./cmd/schemaguard
```

---

## Quick Start

### 1. Launch the Interactive Web Studio

Start the web studio on port 9650:

```bash
schemaguard serve --port 9650
```

Open `http://localhost:9650` in your browser. You can select sample drift scenarios, upload SQL DDL files, or connect live databases.

### 2. Compare Two Databases via CLI

```bash
schemaguard diff \
  --from "postgres://user:pass@staging-db:5432/app" \
  --to "postgres://user:pass@prod-db:5432/app"
```

### 3. Compare a Live Database against a Declarative SQL File

```bash
schemaguard diff \
  --from "postgres://user:pass@prod-db:5432/app" \
  --to "./schema.sql"
```

### 4. Zero-Downtime Safe Migration Generation

Rewrite table-locking operations into expand-and-contract patterns:

```bash
schemaguard diff \
  --from "./schema_v1.sql" \
  --to "./schema_v2.sql" \
  --safe-rewrite \
  --format sql
```

### 5. Snapshot Baseline Schema for Offline Audits

Export schema to a portable JSON snapshot:

```bash
schemaguard snapshot --from "postgres://user:pass@prod:5432/app" -o baseline.json

# Audit local changes against production baseline without credentials:
schemaguard diff --from baseline.json --to "./src/db/schema.ts"
```

### 6. CI/CD Drift Gate & SARIF Security Scanning

Run SchemaGuard in GitHub Actions to block breaking migrations and upload findings to GitHub Security:

```bash
# Markdown report for PR comments:
schemaguard diff --from baseline.sql --to "./schema.prisma" --format markdown > pr_comment.md

# SARIF output for GitHub Code Scanning:
schemaguard check --from baseline.sql --to "./schema.prisma" --format sarif > results.sarif
```

### 7. Generate Rollback SQL Script

```bash
schemaguard rollback \
  --from "./migrations/v1.sql" \
  --to "./migrations/v2.sql" \
  --output ./migrations/v2_rollback.sql
```

### 8. Perform a Transactional Dry Run

Test that a migration runs cleanly against the target database without committing:

```bash
schemaguard dry-run \
  --from "./schema_target.sql" \
  --to "postgres://user:pass@staging-db:5432/app"
```

---

## Architecture

SchemaGuard operates across six core stages:

1. **Inspection and Parsing**: Extracts table definitions, columns, primary keys, foreign keys, unique constraints, check constraints, indexes, and custom enums from live catalogs or declarative files (`.sql`, `.prisma`).
2. **Type Normalization**: Maps database-specific type aliases (for example, `int4` to `integer`, `varchar(255)` to `character varying(255)`) to canonical representation so equivalent types do not register as false positive drift.
3. **AST Schema Diffing**: Computes table, column, index, and constraint deltas with deterministic sorting.
4. **Safety Linter**: Evaluates every change against safety policies categorized by severity (`CRITICAL`, `HIGH_LOCK`, `WARNING`, `SAFE`).
5. **Bidirectional Synthesizer**: Generates forward SQL with topological dependency ordering and inverted rollback SQL with safety assertions.
6. **Execution Engine**: Runs non-destructive simulation via transaction rollback or applies approved migrations with verification.

Detailed design is available in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

---

## Safety Rules and Risk Classification

| Severity | Example Operations | Risk |
|---|---|---|
| **CRITICAL** | `DROP TABLE`, `DROP COLUMN` | Permanent loss of customer data. |
| **HIGH_LOCK** | `ALTER COLUMN TYPE` requiring table rewrite, adding `NOT NULL` without default | Blocks concurrent reads/writes for seconds or minutes. |
| **WARNING** | `DROP INDEX`, `DROP CONSTRAINT`, `DROP NOT NULL` | Performance degradation or relaxation of data integrity constraints. |
| **SAFE** | `ADD COLUMN` nullable, `CREATE INDEX CONCURRENTLY` | Zero-downtime compatible evolution. |

See [docs/SAFETY_RULES.md](docs/SAFETY_RULES.md) for full risk details and zero-downtime mitigation recipes.

---

## Documentation

- [Architecture Guide](docs/ARCHITECTURE.md)
- [Safety Rules & Mitigation Recipes](docs/SAFETY_RULES.md)
- [CLI Reference](docs/CLI_REFERENCE.md)

---

## License

MIT License. See [LICENSE](LICENSE) for details.
