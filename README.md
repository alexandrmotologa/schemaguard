# SchemaGuard

Declarative database schema drift auditor and automated zero-loss rollback generator for PostgreSQL and MySQL.

SchemaGuard inspects live databases, raw SQL DDL files, and Prisma schema definitions. It computes structural diffs between environments, flags destructive data loss statements and table-locking DDL operations, and generates paired forward migration and reverse rollback SQL scripts with safety timeouts.

---

## Capabilities

- **Live and Declarative Diffing**: Compare live databases (PostgreSQL, MySQL), raw SQL DDL files, and Prisma schema definitions.
- **Destructive Operation Detection**: Flags operations that destroy data, including `DROP TABLE` and `DROP COLUMN`.
- **Locking Hazard Analysis**: Identifies DDL statements that acquire `ACCESS EXCLUSIVE` table locks or require full table rewrites, such as type alterations or adding non-null columns without defaults.
- **Paired Forward and Rollback Generation**: Produces the forward migration SQL alongside the inverted rollback SQL script with statement and lock timeouts.
- **Dry-Run Simulation**: Runs migrations inside an isolated transaction (`BEGIN ... ROLLBACK`) on the target database to verify syntax, constraints, and execution time without persisting changes.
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

### 4. CI/CD Drift and Safety Gate

Add SchemaGuard to your CI pipeline to fail builds when destructive changes are detected:

```bash
schemaguard check \
  --from "./migrations/baseline.sql" \
  --to "./schema.prisma" \
  --fail-on-destructive
```

Exit code is `1` if unapproved destructive changes are found, and `0` when the diff is safe or empty.

### 5. Generate Rollback SQL Script

```bash
schemaguard rollback \
  --from "./migrations/v1.sql" \
  --to "./migrations/v2.sql" \
  --output ./migrations/v2_rollback.sql
```

### 6. Perform a Transactional Dry Run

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
