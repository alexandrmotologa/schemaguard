export type Dialect = 'postgres' | 'mysql';

export type SafetySeverity = 'CRITICAL' | 'HIGH_LOCK' | 'WARNING' | 'SAFE';

export type ChangeAction =
  | 'ADD_TABLE'
  | 'DROP_TABLE'
  | 'ADD_COLUMN'
  | 'DROP_COLUMN'
  | 'ALTER_COLUMN_TYPE'
  | 'SET_NOT_NULL'
  | 'DROP_NOT_NULL'
  | 'SET_DEFAULT'
  | 'DROP_DEFAULT'
  | 'ADD_PRIMARY_KEY'
  | 'DROP_PRIMARY_KEY'
  | 'ADD_FOREIGN_KEY'
  | 'DROP_FOREIGN_KEY'
  | 'ADD_UNIQUE_KEY'
  | 'DROP_UNIQUE_KEY'
  | 'ADD_INDEX'
  | 'DROP_INDEX'
  | 'ADD_CHECK_CONSTRAINT'
  | 'DROP_CHECK_CONSTRAINT'
  | 'ADD_ENUM_TYPE'
  | 'DROP_ENUM_TYPE'
  | 'ADD_ENUM_VALUE';

export interface Column {
  name: string;
  data_type: string;
  raw_type: string;
  is_nullable: boolean;
  default_value?: string;
  is_identity?: boolean;
  identity_generation?: string;
  is_generated?: boolean;
}

export interface PrimaryKey {
  name: string;
  columns: string[];
}

export interface ForeignKey {
  name: string;
  columns: string[];
  foreign_table: string;
  foreign_columns: string[];
  on_delete?: string;
  on_update?: string;
}

export interface UniqueKey {
  name: string;
  columns: string[];
}

export interface Index {
  name: string;
  table_name: string;
  columns: string[];
  is_unique: boolean;
  method: string;
  predicate?: string;
  definition?: string;
}

export interface CheckConstraint {
  name: string;
  clause: string;
}

export interface Table {
  name: string;
  schema: string;
  comment?: string;
  columns: Record<string, Column>;
  column_order: string[];
  primary_key?: PrimaryKey;
  foreign_keys: Record<string, ForeignKey>;
  unique_keys: Record<string, UniqueKey>;
  indexes: Record<string, Index>;
  checks: Record<string, CheckConstraint>;
}

export interface Enum {
  name: string;
  schema: string;
  values: string[];
}

export interface DatabaseSchema {
  dialect: Dialect;
  name: string;
  tables: Record<string, Table>;
  enums: Record<string, Enum>;
}

export interface SchemaChange {
  id: string;
  action: ChangeAction;
  table_name?: string;
  column_name?: string;
  constraint_name?: string;
  index_name?: string;
  enum_name?: string;
  old_value?: any;
  new_value?: any;
  description: string;
  severity: SafetySeverity;
  hazard_reason?: string;
  remediation?: string;
}

export interface DiffStats {
  total_changes: number;
  critical_count: number;
  high_lock_count: number;
  warning_count: number;
  safe_count: number;
  tables_added: number;
  tables_dropped: number;
  columns_added: number;
  columns_dropped: number;
  columns_modified: number;
}

export interface SchemaDiff {
  source_dialect: Dialect;
  target_dialect: Dialect;
  source_name: string;
  target_name: string;
  changes: SchemaChange[];
  stats: DiffStats;
}

export interface DemoScenario {
  id: string;
  title: string;
  description: string;
  source_type: string;
  target_type: string;
  source_ddl: string;
  target_ddl: string;
}

export interface StatementResult {
  index: number;
  sql: string;
  duration_ms: number;
  status: 'SUCCESS' | 'FAILED' | 'SKIPPED';
  error?: string;
}

export interface DryRunResult {
  success: boolean;
  total_duration_ms: number;
  statements_executed: number;
  statements: StatementResult[];
  rollback_confirmed: boolean;
  error_message?: string;
}

export interface DiffResponse {
  diff: SchemaDiff;
  forward_sql: string;
  safe_sql: string;
  rollback_sql: string;
  source_schema: DatabaseSchema;
  target_schema: DatabaseSchema;
  error?: string;
}
