package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

func TestSnapshotCreateSaveLoad(t *testing.T) {
	s := model.NewDatabaseSchema(model.DialectPostgres, "test_db")
	table := model.NewTable("users")
	table.AddColumn(&model.Column{Name: "id", DataType: "integer", IsNullable: false})
	table.AddColumn(&model.Column{Name: "email", DataType: "varchar(255)", IsNullable: false})
	s.AddTable(table)

	tmpDir := t.TempDir()
	snapPath := filepath.Join(tmpDir, "snapshot.json")

	if err := SaveSnapshot(s, snapPath); err != nil {
		t.Fatalf("failed saving snapshot: %v", err)
	}

	loaded, err := LoadSnapshot(snapPath)
	if err != nil {
		t.Fatalf("failed loading snapshot: %v", err)
	}

	if loaded.Name != "test_db" {
		t.Errorf("schema name mismatch: got %s, want test_db", loaded.Name)
	}

	uTable := loaded.GetTable("users")
	if uTable == nil || len(uTable.Columns) != 2 {
		t.Fatalf("table users mismatch in loaded snapshot: %+v", uTable)
	}

	// Verify file exists and is valid json
	info, err := os.Stat(snapPath)
	if err != nil || info.Size() == 0 {
		t.Errorf("snapshot file missing or empty")
	}
}
