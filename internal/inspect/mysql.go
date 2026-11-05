package inspect

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
	"github.com/alexandrmotologa/schemaguard/internal/parser"
	_ "github.com/go-sql-driver/mysql"
)

// MySQLInspector inspects a MySQL database catalog using information_schema.
type MySQLInspector struct {
	db         *sql.DB
	schemaName string
}

// NewMySQLInspector connects to MySQL and returns an initialized MySQLInspector.
func NewMySQLInspector(cfg Config) (*MySQLInspector, error) {
	connStr := cfg.ConnectionString
	// Strip mysql:// prefix if present to format standard DSN
	connStr = strings.TrimPrefix(connStr, "mysql://")

	db, err := sql.Open("mysql", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open mysql connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping mysql: %w", err)
	}

	schemaName := cfg.SchemaName
	if schemaName == "" {
		// Attempt to extract database name from DSN
		var currentDB string
		if err := db.QueryRow("SELECT DATABASE()").Scan(&currentDB); err == nil && currentDB != "" {
			schemaName = currentDB
		}
	}

	return &MySQLInspector{
		db:         db,
		schemaName: schemaName,
	}, nil
}

// Close closes the database connection.
func (m *MySQLInspector) Close() error {
	if m.db != nil {
		return m.db.Close()
	}
	return nil
}

// Inspect queries information_schema to construct a DatabaseSchema.
func (m *MySQLInspector) Inspect(ctx context.Context) (*model.DatabaseSchema, error) {
	schema := model.NewDatabaseSchema(model.DialectMySQL, m.schemaName)

	// 1. Inspect Tables
	tableQuery := `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = ? AND table_type = 'BASE TABLE'
		ORDER BY table_name;
	`
	rows, err := m.db.QueryContext(ctx, tableQuery, m.schemaName)
	if err != nil {
		return nil, fmt.Errorf("failed inspecting mysql tables: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var tableName string
		if err := rows.Scan(&tableName); err != nil {
			return nil, err
		}
		table := model.NewTable(tableName)
		table.Schema = m.schemaName
		schema.AddTable(table)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 2. Inspect Columns
	colQuery := `
		SELECT table_name, column_name, column_type, is_nullable, column_default, extra
		FROM information_schema.columns
		WHERE table_schema = ?
		ORDER BY table_name, ordinal_position;
	`
	colRows, err := m.db.QueryContext(ctx, colQuery, m.schemaName)
	if err != nil {
		return nil, fmt.Errorf("failed inspecting mysql columns: %w", err)
	}
	defer colRows.Close()

	for colRows.Next() {
		var (
			tableName     string
			columnName    string
			columnType    string
			isNullableStr string
			columnDefault sql.NullString
			extra         string
		)
		if err := colRows.Scan(&tableName, &columnName, &columnType, &isNullableStr, &columnDefault, &extra); err != nil {
			return nil, err
		}

		table := schema.GetTable(tableName)
		if table == nil {
			continue
		}

		isNullable := strings.EqualFold(isNullableStr, "YES")
		normType := parser.NormalizeType(columnType, model.DialectMySQL)

		var defPtr *string
		if columnDefault.Valid {
			defPtr = &columnDefault.String
		}
		normDefault := parser.NormalizeDefault(defPtr)

		isIdentity := strings.Contains(strings.ToLower(extra), "auto_increment")

		col := &model.Column{
			Name:         columnName,
			DataType:     normType,
			RawType:      columnType,
			IsNullable:   isNullable,
			DefaultValue: normDefault,
			IsIdentity:   isIdentity,
		}
		table.AddColumn(col)
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	// 3. Inspect Constraints (Primary Key, Foreign Keys, Unique Keys)
	conQuery := `
		SELECT
			tc.constraint_name,
			tc.constraint_type,
			tc.table_name,
			kcu.column_name,
			COALESCE(kcu.referenced_table_name, ''),
			COALESCE(kcu.referenced_column_name, '')
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
			AND tc.table_name = kcu.table_name
		WHERE tc.table_schema = ?
		ORDER BY tc.table_name, tc.constraint_name, kcu.ordinal_position;
	`
	conRows, err := m.db.QueryContext(ctx, conQuery, m.schemaName)
	if err != nil {
		return nil, fmt.Errorf("failed inspecting mysql constraints: %w", err)
	}
	defer conRows.Close()

	for conRows.Next() {
		var (
			conName      string
			conType      string
			tableName    string
			colName      string
			refTable     string
			refCol       string
		)
		if err := conRows.Scan(&conName, &conType, &tableName, &colName, &refTable, &refCol); err != nil {
			return nil, err
		}

		table := schema.GetTable(tableName)
		if table == nil {
			continue
		}

		switch conType {
		case "PRIMARY KEY":
			if table.PrimaryKey == nil {
				table.PrimaryKey = &model.PrimaryKey{
					Name:    conName,
					Columns: []string{colName},
				}
			} else {
				table.PrimaryKey.Columns = append(table.PrimaryKey.Columns, colName)
			}
		case "UNIQUE":
			if u, exists := table.UniqueKeys[conName]; exists {
				u.Columns = append(u.Columns, colName)
			} else {
				table.UniqueKeys[conName] = &model.UniqueKey{
					Name:    conName,
					Columns: []string{colName},
				}
			}
		case "FOREIGN KEY":
			if fk, exists := table.ForeignKeys[conName]; exists {
				fk.Columns = append(fk.Columns, colName)
				fk.ForeignColumns = append(fk.ForeignColumns, refCol)
			} else {
				table.ForeignKeys[conName] = &model.ForeignKey{
					Name:           conName,
					Columns:        []string{colName},
					ForeignTable:   refTable,
					ForeignColumns: []string{refCol},
				}
			}
		}
	}
	if err := conRows.Err(); err != nil {
		return nil, err
	}

	// 4. Inspect Indexes
	idxQuery := `
		SELECT table_name, index_name, non_unique, column_name, index_type
		FROM information_schema.statistics
		WHERE table_schema = ? AND index_name != 'PRIMARY'
		ORDER BY table_name, index_name, seq_in_index;
	`
	idxRows, err := m.db.QueryContext(ctx, idxQuery, m.schemaName)
	if err != nil {
		return nil, fmt.Errorf("failed inspecting mysql indexes: %w", err)
	}
	defer idxRows.Close()

	for idxRows.Next() {
		var (
			tableName  string
			indexName  string
			nonUnique  int
			columnName string
			indexType  string
		)
		if err := idxRows.Scan(&tableName, &indexName, &nonUnique, &columnName, &indexType); err != nil {
			return nil, err
		}

		table := schema.GetTable(tableName)
		if table == nil {
			continue
		}

		idx, exists := table.Indexes[indexName]
		if !exists {
			idx = &model.Index{
				Name:      indexName,
				TableName: tableName,
				Columns:   []string{columnName},
				IsUnique:  nonUnique == 0,
				Method:    strings.ToLower(indexType),
			}
			table.Indexes[indexName] = idx
		} else {
			idx.Columns = append(idx.Columns, columnName)
		}
	}

	return schema, idxRows.Err()
}
