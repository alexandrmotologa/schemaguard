# SchemaGuard Safety Rules and Zero-Downtime Recipes

This guide describes each safety rule implemented in SchemaGuard, the risks associated with flagged statements, and recommended zero-downtime remediation recipes.

---

## Risk Classifications

### 1. CRITICAL: Permanent Data Loss

#### Rule: DROP_TABLE
- **Risk**: Deletes all data in the table and its associated indexes and constraints.
- **Remediation**:
  1. Verify the table is no longer referenced by any application code or background job.
  2. Rename table to `deprecated_<table_name>` for at least one sprint cycle.
  3. Archive table data to cold storage or an analytical warehouse.
  4. Drop the table only after confirming zero queries access it.

#### Rule: DROP_COLUMN
- **Risk**: Deletes all values stored in that column across all rows permanently.
- **Remediation**:
  1. Remove all reads and writes to this column from application code and deploy.
  2. Mark the column as ignored or deprecated in the application layer.
  3. Drop defaults or constraints attached to the column.
  4. Execute `ALTER TABLE ... DROP COLUMN ...` during low-traffic maintenance or after archival.

---

## 2. HIGH_LOCK: Table Locks and Rewrites

#### Rule: ALTER_COLUMN_TYPE
- **Risk**: Changing a column type (for example, from `integer` to `bigint` or `varchar(50)` to `text`) in PostgreSQL often requires a full table rewrite while holding an `ACCESS EXCLUSIVE` lock. Reads and writes against the table are blocked for the duration of the rewrite.
- **Remediation (Expand and Contract Pattern)**:
  1. Add a new column with the target type: `ALTER TABLE users ADD COLUMN age_v2 bigint;`
  2. Backfill existing rows in batches with pause intervals to avoid database load spikes.
  3. Use database triggers or dual-write application logic to write to both columns.
  4. Point application reads to `age_v2`.
  5. Drop the old column after validation.

#### Rule: ADD_COLUMN_NOT_NULL_WITHOUT_DEFAULT
- **Risk**: In older PostgreSQL versions or when evaluated with dynamic expressions, adding a `NOT NULL` column without a default value fails immediately on existing tables with rows, or requires table rewrites.
- **Remediation**:
  1. Add the column as nullable: `ALTER TABLE orders ADD COLUMN status text;`
  2. Backfill null rows with a valid value in manageable batches.
  3. Add a check constraint without validation:
     ```sql
     ALTER TABLE orders ADD CONSTRAINT check_status_not_null CHECK (status IS NOT NULL) NOT VALID;
     ```
  4. Validate the constraint concurrently without holding exclusive locks:
     ```sql
     ALTER TABLE orders VALIDATE CONSTRAINT check_status_not_null;
     ```

#### Rule: CREATE_INDEX_NON_CONCURRENT
- **Risk**: Standard `CREATE INDEX` in PostgreSQL acquires a `SHARE` lock on the target table, blocking all concurrent `INSERT`, `UPDATE`, and `DELETE` queries until the entire index build completes.
- **Remediation**:
  - Always use `CREATE INDEX CONCURRENTLY` in PostgreSQL:
    ```sql
    CREATE INDEX CONCURRENTLY idx_users_email ON users(email);
    ```
  - Note: Concurrent index operations cannot execute within an explicit `BEGIN ... COMMIT` transaction block.

---

## 3. WARNING: Operational and Performance Risks

#### Rule: DROP_INDEX
- **Risk**: Dropping an index may cause sudden query latency spikes if production workloads rely on that index for filtering or joins.
- **Remediation**:
  1. Check index usage statistics in `pg_stat_user_indexes` (PostgreSQL) or `sys.schema_unused_indexes` (MySQL).
  2. Confirm `idx_scan` count is zero over several weeks of typical traffic.
  3. Drop concurrently if supported by the engine.

#### Rule: DROP_CONSTRAINT
- **Risk**: Dropping foreign key or unique constraints eliminates data integrity safeguards, allowing orphaned or duplicate records to be inserted.
- **Remediation**:
  - Confirm the integrity rule has been migrated to the application layer or superseded by an updated constraint.

#### Rule: MISSING_FK_INDEX
- **Risk**: Creating a foreign key constraint without a corresponding index on the child referencing columns causes sequential scans on the child table whenever rows in the parent table are deleted or their primary keys updated. This takes aggressive table locks and causes severe latency spikes under high write concurrency.
- **Remediation**:
  - Create a supporting index concurrently on the child table foreign key column(s):
    ```sql
    CREATE INDEX CONCURRENTLY idx_child_parent_id ON child_table (parent_id);
    ```

---

## 4. SAFE: Zero-Downtime Operations

Operations classified as `SAFE` can be applied directly:
- `ADD COLUMN` nullable.
- `ADD COLUMN` with a constant default in PostgreSQL 11+ (stored in catalog metadata without table rewrite).
- `CREATE INDEX CONCURRENTLY`.
- `ADD ENUM VALUE`.
