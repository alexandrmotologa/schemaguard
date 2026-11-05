package inspect

import (
	"testing"
)

func TestNewInspectorSchemeValidation(t *testing.T) {
	tests := []struct {
		conn      string
		expectErr bool
	}{
		{"invalid://something", true},
		{"sqlite3://db.sqlite", true},
	}

	for _, tt := range tests {
		_, err := NewInspector(Config{ConnectionString: tt.conn})
		if (err != nil) != tt.expectErr {
			t.Errorf("NewInspector(%q) error = %v; expectErr = %v", tt.conn, err, tt.expectErr)
		}
	}
}
