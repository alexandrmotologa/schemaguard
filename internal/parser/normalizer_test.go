package parser

import (
	"testing"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

func TestNormalizeTypePostgres(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"character varying(255)", "varchar(255)"},
		{"VARCHAR(100)", "varchar(100)"},
		{"int4", "integer"},
		{"int", "integer"},
		{"INTEGER", "integer"},
		{"int8", "bigint"},
		{"bigint", "bigint"},
		{"bool", "boolean"},
		{"BOOLEAN", "boolean"},
		{"timestamp with time zone", "timestamptz"},
		{"timestamptz(6)", "timestamptz(6)"},
		{"timestamp without time zone", "timestamp"},
		{"text[]", "text[]"},
		{"_int4", "integer[]"},
		{"double precision", "double precision"},
		{"float8", "double precision"},
		{"jsonb", "jsonb"},
	}

	for _, tt := range tests {
		got := NormalizeType(tt.input, model.DialectPostgres)
		if got != tt.expected {
			t.Errorf("NormalizeType(%q) = %q; want %q", tt.input, got, tt.expected)
		}
	}
}

func TestNormalizeDefault(t *testing.T) {
	def1 := "'active'::character varying"
	if res := NormalizeDefault(&def1); res == nil || *res != "'active'" {
		t.Errorf("NormalizeDefault(%q) = %v; want 'active'", def1, res)
	}

	def2 := "now()"
	if res := NormalizeDefault(&def2); res == nil || *res != "CURRENT_TIMESTAMP" {
		t.Errorf("NormalizeDefault(%q) = %v; want CURRENT_TIMESTAMP", def2, res)
	}

	def3 := "((100))"
	if res := NormalizeDefault(&def3); res == nil || *res != "100" {
		t.Errorf("NormalizeDefault(%q) = %v; want 100", def3, res)
	}

	defNull := "NULL::text"
	if res := NormalizeDefault(&defNull); res != nil {
		t.Errorf("NormalizeDefault(%q) = %v; want nil", defNull, *res)
	}
}

func TestTypesMatch(t *testing.T) {
	if !TypesMatch("character varying(50)", "varchar(50)", model.DialectPostgres) {
		t.Errorf("expected character varying(50) and varchar(50) to match")
	}
	if !TypesMatch("int4", "integer", model.DialectPostgres) {
		t.Errorf("expected int4 and integer to match")
	}
	if TypesMatch("integer", "bigint", model.DialectPostgres) {
		t.Errorf("integer and bigint should not match")
	}
}
