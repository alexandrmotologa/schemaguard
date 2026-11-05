package snapshot

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

const FormatVersion = "schemaguard/snapshot/v1"

// Snapshot represents a versioned, portable schema export.
type Snapshot struct {
	Format    string                `json:"format"`
	Version   string                `json:"version"`
	Timestamp string                `json:"timestamp"`
	Checksum  string                `json:"checksum"`
	Schema    *model.DatabaseSchema `json:"schema"`
}

// CreateSnapshot serializes a DatabaseSchema into a verifiable Snapshot struct.
func CreateSnapshot(s *model.DatabaseSchema) (*Snapshot, error) {
	schemaBytes, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("serializing schema: %w", err)
	}

	hash := sha256.Sum256(schemaBytes)
	checksum := hex.EncodeToString(hash[:])

	return &Snapshot{
		Format:    FormatVersion,
		Version:   "1.0.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Checksum:  checksum,
		Schema:    s,
	}, nil
}

// SaveSnapshot saves a schema snapshot to a JSON file.
func SaveSnapshot(s *model.DatabaseSchema, path string) error {
	snap, err := CreateSnapshot(s)
	if err != nil {
		return err
	}

	bytes, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, bytes, 0644)
}

// LoadSnapshot reads and parses a Snapshot from file, returning the underlying DatabaseSchema.
func LoadSnapshot(path string) (*model.DatabaseSchema, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseSnapshot(data)
}

// ParseSnapshot unmarshals a snapshot JSON byte slice.
func ParseSnapshot(data []byte) (*model.DatabaseSchema, error) {
	var snap Snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, fmt.Errorf("parsing snapshot json: %w", err)
	}

	if snap.Schema == nil {
		return nil, fmt.Errorf("snapshot missing schema body")
	}

	return snap.Schema, nil
}
