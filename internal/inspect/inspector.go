package inspect

import (
	"context"
	"fmt"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

// Inspector defines the interface for database catalog introspection.
type Inspector interface {
	Inspect(ctx context.Context) (*model.DatabaseSchema, error)
	Close() error
}

// Config specifies connection and schema parameters.
type Config struct {
	ConnectionString string
	SchemaName       string // default "public" for PostgreSQL
}

// NewInspector creates an Inspector based on the connection string prefix or scheme.
func NewInspector(cfg Config) (Inspector, error) {
	conn := strings.TrimSpace(cfg.ConnectionString)
	if strings.HasPrefix(conn, "postgres://") || strings.HasPrefix(conn, "postgresql://") {
		return NewPostgresInspector(cfg)
	}
	if strings.HasPrefix(conn, "mysql://") || strings.Contains(conn, "@tcp(") {
		return NewMySQLInspector(cfg)
	}
	return nil, fmt.Errorf("unsupported database scheme in connection string: %s", conn)
}
