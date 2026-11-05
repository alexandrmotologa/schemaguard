package model

import (
	"sort"
	"strings"
)

// Dialect represents the SQL dialect of the inspected or parsed database.
type Dialect string

const (
	DialectPostgres Dialect = "postgres"
	DialectMySQL    Dialect = "mysql"
)

// DatabaseSchema represents the complete structural state of a database schema.
type DatabaseSchema struct {
	Dialect Dialect           `json:"dialect"`
	Name    string            `json:"name"`
	Tables  map[string]*Table `json:"tables"`
	Enums   map[string]*Enum  `json:"enums"`
}

// NewDatabaseSchema creates an initialized DatabaseSchema.
func NewDatabaseSchema(dialect Dialect, name string) *DatabaseSchema {
	return &DatabaseSchema{
		Dialect: dialect,
		Name:    name,
		Tables:  make(map[string]*Table),
		Enums:   make(map[string]*Enum),
	}
}

// GetTable returns a table by name (case-insensitive fallback).
func (s *DatabaseSchema) GetTable(name string) *Table {
	if t, ok := s.Tables[name]; ok {
		return t
	}
	lower := strings.ToLower(name)
	for k, v := range s.Tables {
		if strings.ToLower(k) == lower {
			return v
		}
	}
	return nil
}

// AddTable registers a table into the schema.
func (s *DatabaseSchema) AddTable(table *Table) {
	s.Tables[table.Name] = table
}

// SortedTableNames returns table names sorted alphabetically.
func (s *DatabaseSchema) SortedTableNames() []string {
	names := make([]string, 0, len(s.Tables))
	for name := range s.Tables {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// SortedEnumNames returns enum names sorted alphabetically.
func (s *DatabaseSchema) SortedEnumNames() []string {
	names := make([]string, 0, len(s.Enums))
	for name := range s.Enums {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Table represents a database table definition.
type Table struct {
	Name        string                      `json:"name"`
	Schema      string                      `json:"schema"`
	Comment     string                      `json:"comment,omitempty"`
	Columns     map[string]*Column          `json:"columns"`
	ColumnOrder []string                    `json:"column_order"`
	PrimaryKey  *PrimaryKey                 `json:"primary_key,omitempty"`
	ForeignKeys map[string]*ForeignKey      `json:"foreign_keys"`
	UniqueKeys  map[string]*UniqueKey       `json:"unique_keys"`
	Indexes     map[string]*Index           `json:"indexes"`
	Checks      map[string]*CheckConstraint `json:"checks"`
}

// NewTable creates an initialized Table struct.
func NewTable(name string) *Table {
	return &Table{
		Name:        name,
		Schema:      "public",
		Columns:     make(map[string]*Column),
		ColumnOrder: make([]string, 0),
		ForeignKeys: make(map[string]*ForeignKey),
		UniqueKeys:  make(map[string]*UniqueKey),
		Indexes:     make(map[string]*Index),
		Checks:      make(map[string]*CheckConstraint),
	}
}

// AddColumn adds a column maintaining order.
func (t *Table) AddColumn(col *Column) {
	if _, exists := t.Columns[col.Name]; !exists {
		t.ColumnOrder = append(t.ColumnOrder, col.Name)
	}
	t.Columns[col.Name] = col
}

// GetColumn retrieves a column by name.
func (t *Table) GetColumn(name string) *Column {
	if c, ok := t.Columns[name]; ok {
		return c
	}
	lower := strings.ToLower(name)
	for k, v := range t.Columns {
		if strings.ToLower(k) == lower {
			return v
		}
	}
	return nil
}

// OrderedColumns returns columns in order of definition.
func (t *Table) OrderedColumns() []*Column {
	cols := make([]*Column, 0, len(t.ColumnOrder))
	for _, name := range t.ColumnOrder {
		if col, ok := t.Columns[name]; ok {
			cols = append(cols, col)
		}
	}
	return cols
}

// Column represents a single table column.
type Column struct {
	Name               string  `json:"name"`
	DataType           string  `json:"data_type"` // Normalized data type
	RawType            string  `json:"raw_type"`  // Engine specific original type
	IsNullable         bool    `json:"is_nullable"`
	DefaultValue       *string `json:"default_value,omitempty"`
	IsIdentity         bool    `json:"is_identity"`
	IdentityGeneration string  `json:"identity_generation,omitempty"`
	IsGenerated        bool    `json:"is_generated"`
	GenerationExpr     string  `json:"generation_expr,omitempty"`
	Collation          string  `json:"collation,omitempty"`
	Comment            string  `json:"comment,omitempty"`
}

// PrimaryKey represents the primary key constraint of a table.
type PrimaryKey struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
}

// ForeignKey represents a referential foreign key constraint.
type ForeignKey struct {
	Name           string   `json:"name"`
	Columns        []string `json:"columns"`
	ForeignTable   string   `json:"foreign_table"`
	ForeignColumns []string `json:"foreign_columns"`
	OnDelete       string   `json:"on_delete,omitempty"`
	OnUpdate       string   `json:"on_update,omitempty"`
}

// UniqueKey represents a unique constraint.
type UniqueKey struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
}

// Index represents a database index (B-tree, GIN, etc.).
type Index struct {
	Name       string   `json:"name"`
	TableName  string   `json:"table_name"`
	Columns    []string `json:"columns"`
	IsUnique   bool     `json:"is_unique"`
	Method     string   `json:"method"` // btree, gin, gist, brin, hash
	Predicate  string   `json:"predicate,omitempty"`
	Definition string   `json:"definition,omitempty"`
}

// CheckConstraint represents a CHECK constraint expression.
type CheckConstraint struct {
	Name   string `json:"name"`
	Clause string `json:"clause"`
}

// Enum represents a custom database enum type.
type Enum struct {
	Name   string   `json:"name"`
	Schema string   `json:"schema"`
	Values []string `json:"values"`
}
