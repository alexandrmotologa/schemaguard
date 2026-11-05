# SchemaGuard Architecture

This document describes the internal components, data flows, and design invariants of SchemaGuard.

## Core Pipeline

```
[Source] -> Inspector / Parser -> DatabaseSchema \
                                                   -> AST Diff Engine -> SchemaDiff -> Safety Linter -> Synthesizer -> Output
[Target] -> Inspector / Parser -> DatabaseSchema /
```

### 1. Unified Schema Model (`internal/model`)

All sources (live databases, raw SQL DDL, and Prisma schema files) are parsed into an in-memory `DatabaseSchema` struct:

```go
type DatabaseSchema struct {
    Dialect     Dialect                // Postgres or MySQL
    Tables      map[string]*Table
    Enums       map[string]*Enum
}

type Table struct {
    Name        string
    Columns     map[string]*Column
    PrimaryKey  *PrimaryKey
    ForeignKeys map[string]*ForeignKey
    UniqueKeys  map[string]*UniqueKey
    Indexes     map[string]*Index
    Checks      map[string]*CheckConstraint
}
```

This model is decoupled from the extraction mechanism, allowing live database catalogs and declarative text files to be compared interchangeably.

### 2. Catalog Inspection Engine (`internal/inspect`)

- **PostgreSQL Inspector**: Connects via `github.com/jackc/pgx/v5`. It inspects `pg_catalog.pg_class`, `pg_catalog.pg_attribute`, `pg_catalog.pg_type`, `pg_catalog.pg_constraint`, and `pg_catalog.pg_index` within the designated schema search path (defaulting to `public`).
- **MySQL Inspector**: Connects via `github.com/go-sql-driver/mysql`. It inspects `information_schema.tables`, `information_schema.columns`, `information_schema.table_constraints`, and `information_schema.statistics`.

### 3. Declarative Schema Parsers (`internal/parser`)

- **SQL DDL Parser**: Reads plain SQL files containing `CREATE TABLE`, `CREATE INDEX`, `ALTER TABLE ADD CONSTRAINT`, and `CREATE TYPE` statements. It tokenizes and parses column types, nullability, defaults, primary keys, and foreign key references.
- **Prisma Parser**: Reads `schema.prisma` files, extracting `model` blocks, scalar and relation fields, and field and block attributes (`@id`, `@unique`, `@default`, `@relation`, `@@index`). It maps Prisma types (`Int`, `String`, `Boolean`, `DateTime`, `Json`, `BigInt`, `Decimal`, `Bytes`) into dialect-specific types.
- **Type Normalizer**: Canonicalizes type representations across database systems and user inputs so that semantically equivalent types (such as `character varying(255)` and `varchar(255)`, or `int4` and `integer`) do not produce false drift.

### 4. AST Schema Diff Engine (`internal/diff`)

The diff engine compares two `DatabaseSchema` models:
- Discovers missing or extra tables.
- Discovers missing, extra, or modified columns (data type, nullability, default expression).
- Discovers differences in primary keys, foreign keys, unique constraints, and indexes.
- Produces an ordered list of `SchemaChange` items with deterministic sorting so diffs remain reproducible across runs.

### 5. Destructive Safety Linter (`internal/diff/safety_rules.go`)

Every change detected in the diff is evaluated by the safety linter:
- **CRITICAL**: Irreversible data loss (`DROP TABLE`, `DROP COLUMN`).
- **HIGH_LOCK**: Operations that acquire `ACCESS EXCLUSIVE` table locks or require full table rewrites (such as type alterations, adding non-null columns without defaults on populated tables, or adding indexes without concurrent options).
- **WARNING**: Operations that degrade query performance or loosen integrity constraints (`DROP INDEX`, `DROP CONSTRAINT`, dropping `NOT NULL`).
- **SAFE**: Zero-downtime compatible changes (`ADD COLUMN` nullable, `CREATE INDEX CONCURRENTLY`).

Each flagged item includes a human-readable explanation and a practical zero-downtime remediation recipe.

### 6. Bidirectional SQL Synthesizer (`internal/synthesizer`)

- **Forward Migration**:
  - Orders DDL statements topologically so referenced tables and types exist before dependent foreign keys.
  - Injects safety guard statements:
    ```sql
    SET lock_timeout = '2s';
    SET statement_timeout = '60s';
    BEGIN;
    ...
    COMMIT;
    ```
- **Reverse Rollback**:
  - Inverts each change mathematically in reverse topological order.
  - Added columns turn into `DROP COLUMN`.
  - Dropped columns generate restoration DDL alongside safety comments explaining that dropped data must be restored from backups.
  - Type alterations revert to previous data types.
  - Dropped indexes regenerate their previous definitions.

### 7. Execution Runner (`internal/runner`)

- **Dry-Run**: Connects to the target database and executes the generated forward migration inside a `BEGIN; ... ROLLBACK;` transaction. It measures statement execution time and detects syntax or constraint violations without modifying persistent state.
- **Apply**: Connects to the target database and executes the migration inside a `BEGIN; ... COMMIT;` transaction when approved.

### 8. Web Studio & HTTP API (`internal/server`)

The Go binary serves a JSON REST API and embeds the compiled React 19 single-page application using `//go:embed`.
- `/api/diff`: Receives source and target connection strings or schema contents, parses them, and returns structural diffs.
- `/api/lint`: Returns safety findings with severity levels and mitigation steps.
- `/api/synthesize`: Returns formatted forward migration and rollback SQL.
- `/api/dry-run`: Runs transactional simulation against a live database.
- `/api/demos`: Supplies realistic pre-configured drift scenarios for local evaluation.
