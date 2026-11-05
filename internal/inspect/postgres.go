package inspect

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
	"github.com/alexandrmotologa/schemaguard/internal/parser"
	"github.com/jackc/pgx/v5"
)

// PostgresInspector inspects a PostgreSQL database catalog using pgx/v5.
type PostgresInspector struct {
	conn       *pgx.Conn
	schemaName string
}

// NewPostgresInspector establishes a connection and returns a PostgresInspector.
func NewPostgresInspector(cfg Config) (*PostgresInspector, error) {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.ConnectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	schema := cfg.SchemaName
	if schema == "" {
		schema = "public"
	}

	return &PostgresInspector{
		conn:       conn,
		schemaName: schema,
	}, nil
}

// Close closes the database connection.
func (p *PostgresInspector) Close() error {
	if p.conn != nil {
		return p.conn.Close(context.Background())
	}
	return nil
}

// Inspect queries pg_catalog to assemble a complete DatabaseSchema.
func (p *PostgresInspector) Inspect(ctx context.Context) (*model.DatabaseSchema, error) {
	schema := model.NewDatabaseSchema(model.DialectPostgres, p.schemaName)

	// 1. Inspect Enums
	if err := p.inspectEnums(ctx, schema); err != nil {
		return nil, fmt.Errorf("failed inspecting enums: %w", err)
	}

	// 2. Inspect Tables
	if err := p.inspectTables(ctx, schema); err != nil {
		return nil, fmt.Errorf("failed inspecting tables: %w", err)
	}

	// 3. Inspect Columns
	if err := p.inspectColumns(ctx, schema); err != nil {
		return nil, fmt.Errorf("failed inspecting columns: %w", err)
	}

	// 4. Inspect Constraints (PK, FK, Unique, Check)
	if err := p.inspectConstraints(ctx, schema); err != nil {
		return nil, fmt.Errorf("failed inspecting constraints: %w", err)
	}

	// 5. Inspect Indexes
	if err := p.inspectIndexes(ctx, schema); err != nil {
		return nil, fmt.Errorf("failed inspecting indexes: %w", err)
	}

	return schema, nil
}

func (p *PostgresInspector) inspectEnums(ctx context.Context, s *model.DatabaseSchema) error {
	query := `
		SELECT
			t.typname AS enum_name,
			e.enumlabel AS enum_value
		FROM pg_type t
		JOIN pg_enum e ON e.enumtypid = t.oid
		JOIN pg_namespace n ON n.oid = t.typnamespace
		WHERE n.nspname = $1
		ORDER BY t.typname, e.enumsortorder;
	`
	rows, err := p.conn.Query(ctx, query, p.schemaName)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var enumName, enumValue string
		if err := rows.Scan(&enumName, &enumValue); err != nil {
			return err
		}
		enum, ok := s.Enums[enumName]
		if !ok {
			enum = &model.Enum{
				Name:   enumName,
				Schema: p.schemaName,
				Values: make([]string, 0),
			}
			s.Enums[enumName] = enum
		}
		enum.Values = append(enum.Values, enumValue)
	}
	return rows.Err()
}

func (p *PostgresInspector) inspectTables(ctx context.Context, s *model.DatabaseSchema) error {
	query := `
		SELECT c.relname
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE n.nspname = $1 AND c.relkind IN ('r', 'p')
		ORDER BY c.relname;
	`
	rows, err := p.conn.Query(ctx, query, p.schemaName)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return err
		}
		table := model.NewTable(tableName)
		table.Schema = p.schemaName
		s.AddTable(table)
	}
	return rows.Err()
}

func (p *PostgresInspector) inspectColumns(ctx context.Context, s *model.DatabaseSchema) error {
	query := `
		SELECT
			c.relname AS table_name,
			a.attname AS column_name,
			format_type(a.atttypid, a.atttypmod) AS formatted_type,
			t.typname AS base_type,
			NOT a.attnotnull AS is_nullable,
			pg_get_expr(d.adbin, d.adrelid) AS default_expr,
			a.attidentity AS identity_type,
			a.attgenerated AS generated_type
		FROM pg_attribute a
		JOIN pg_class c ON c.oid = a.attrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_type t ON t.oid = a.atttypid
		LEFT JOIN pg_attrdef d ON d.adrelid = a.attrelid AND d.adnum = a.attnum
		WHERE n.nspname = $1
		  AND c.relkind IN ('r', 'p')
		  AND a.attnum > 0
		  AND NOT a.attisdropped
		ORDER BY c.relname, a.attnum;
	`
	rows, err := p.conn.Query(ctx, query, p.schemaName)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			tableName     string
			columnName    string
			formattedType string
			baseType      string
			isNullable    bool
			defaultExpr   *string
			identityType  string
			generatedType string
		)

		if err := rows.Scan(
			&tableName,
			&columnName,
			&formattedType,
			&baseType,
			&isNullable,
			&defaultExpr,
			&identityType,
			&generatedType,
		); err != nil {
			return err
		}

		table := s.GetTable(tableName)
		if table == nil {
			continue
		}

		normType := parser.NormalizeType(formattedType, model.DialectPostgres)
		normDefault := parser.NormalizeDefault(defaultExpr)

		col := &model.Column{
			Name:         columnName,
			DataType:     normType,
			RawType:      formattedType,
			IsNullable:   isNullable,
			DefaultValue: normDefault,
			IsIdentity:   identityType == "a" || identityType == "d",
			IsGenerated:  generatedType != "" && generatedType != "\x00",
		}
		if identityType == "a" {
			col.IdentityGeneration = "ALWAYS"
		} else if identityType == "d" {
			col.IdentityGeneration = "BY DEFAULT"
		}

		table.AddColumn(col)
	}
	return rows.Err()
}

func (p *PostgresInspector) inspectConstraints(ctx context.Context, s *model.DatabaseSchema) error {
	query := `
		SELECT
			con.conname AS constraint_name,
			con.contype::text AS constraint_type,
			c.relname AS table_name,
			ARRAY(
				SELECT a.attname
				FROM unnest(con.conkey) k
				JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = k
			) AS columns,
			COALESCE(f.relname, '') AS foreign_table,
			ARRAY(
				SELECT a.attname
				FROM unnest(con.confkey) k
				JOIN pg_attribute a ON a.attrelid = con.confrelid AND a.attnum = k
			) AS foreign_columns,
			con.confdeltype::text AS on_delete,
			con.confupdtype::text AS on_update,
			pg_get_constraintdef(con.oid) AS definition
		FROM pg_constraint con
		JOIN pg_class c ON c.oid = con.conrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		LEFT JOIN pg_class f ON f.oid = con.confrelid
		WHERE n.nspname = $1
		ORDER BY c.relname, con.conname;
	`
	rows, err := p.conn.Query(ctx, query, p.schemaName)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			conName      string
			conType      string
			tableName    string
			columns      []string
			foreignTable string
			foreignCols  []string
			onDelete     string
			onUpdate     string
			definition   string
		)

		if err := rows.Scan(
			&conName,
			&conType,
			&tableName,
			&columns,
			&foreignTable,
			&foreignCols,
			&onDelete,
			&onUpdate,
			&definition,
		); err != nil {
			return err
		}

		table := s.GetTable(tableName)
		if table == nil {
			continue
		}

		switch conType {
		case "p":
			table.PrimaryKey = &model.PrimaryKey{
				Name:    conName,
				Columns: columns,
			}
		case "u":
			table.UniqueKeys[conName] = &model.UniqueKey{
				Name:    conName,
				Columns: columns,
			}
		case "f":
			table.ForeignKeys[conName] = &model.ForeignKey{
				Name:           conName,
				Columns:        columns,
				ForeignTable:   foreignTable,
				ForeignColumns: foreignCols,
				OnDelete:       decodePostgresAction(onDelete),
				OnUpdate:       decodePostgresAction(onUpdate),
			}
		case "c":
			clause := strings.TrimPrefix(definition, "CHECK ")
			clause = strings.Trim(clause, "()")
			table.Checks[conName] = &model.CheckConstraint{
				Name:   conName,
				Clause: clause,
			}
		}
	}
	return rows.Err()
}

func (p *PostgresInspector) inspectIndexes(ctx context.Context, s *model.DatabaseSchema) error {
	query := `
		SELECT
			c.relname AS table_name,
			i.relname AS index_name,
			am.amname AS access_method,
			ix.indisunique AS is_unique,
			pg_get_indexdef(ix.indexrelid) AS index_def,
			COALESCE(pg_get_expr(ix.indpred, ix.indrelid), '') AS predicate,
			ARRAY(
				SELECT a.attname
				FROM unnest(ix.indkey) k
				JOIN pg_attribute a ON a.attrelid = ix.indrelid AND a.attnum = k
			) AS columns
		FROM pg_index ix
		JOIN pg_class c ON c.oid = ix.indrelid
		JOIN pg_class i ON i.oid = ix.indexrelid
		JOIN pg_namespace n ON n.oid = c.relnamespace
		JOIN pg_am am ON am.oid = i.relam
		WHERE n.nspname = $1
		  AND NOT ix.indisprimary
		ORDER BY c.relname, i.relname;
	`
	rows, err := p.conn.Query(ctx, query, p.schemaName)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			tableName    string
			indexName    string
			accessMethod string
			isUnique     bool
			indexDef     string
			predicate    string
			columns      []string
		)

		if err := rows.Scan(
			&tableName,
			&indexName,
			&accessMethod,
			&isUnique,
			&indexDef,
			&predicate,
			&columns,
		); err != nil {
			return err
		}

		table := s.GetTable(tableName)
		if table == nil {
			continue
		}

		table.Indexes[indexName] = &model.Index{
			Name:       indexName,
			TableName:  tableName,
			Columns:    columns,
			IsUnique:   isUnique,
			Method:     accessMethod,
			Predicate:  predicate,
			Definition: indexDef,
		}
	}
	return rows.Err()
}

func decodePostgresAction(action string) string {
	switch action {
	case "c":
		return "CASCADE"
	case "n":
		return "SET NULL"
	case "d":
		return "SET DEFAULT"
	case "r":
		return "RESTRICT"
	case "a":
		return "NO ACTION"
	default:
		return "NO ACTION"
	}
}
