package parser

import (
	"regexp"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

var (
	parenRegex   = regexp.MustCompile(`\s*\(\s*([^)]*)\s*\)`)
	arrayRegex   = regexp.MustCompile(`\[\]$`)
	pgCastRegex  = regexp.MustCompile(`::[a-zA-Z0-9_\s"\[\]]+$`)
	spacesRegex  = regexp.MustCompile(`\s+`)
	bracketRegex = regexp.MustCompile(`^'(.*)'$`)
)

// NormalizeType converts engine-specific or alias type strings into a canonical form.
func NormalizeType(rawType string, dialect model.Dialect) string {
	t := strings.TrimSpace(strings.ToLower(rawType))
	if t == "" {
		return ""
	}

	// Collapse multiple spaces
	t = spacesRegex.ReplaceAllString(t, " ")

	isArray := false
	if strings.HasSuffix(t, "[]") || strings.HasPrefix(t, "_") {
		isArray = true
		t = strings.TrimSuffix(t, "[]")
		t = strings.TrimPrefix(t, "_")
	}

	// Extract precision/scale or length e.g. varchar(255)
	var params string
	if match := parenRegex.FindStringSubmatch(t); len(match) > 1 {
		params = strings.TrimSpace(match[1])
		t = strings.TrimSpace(parenRegex.ReplaceAllString(t, ""))
	}

	var normalized string

	switch dialect {
	case model.DialectMySQL:
		normalized = normalizeMySQLType(t, params)
	case model.DialectPostgres:
		fallthrough
	default:
		normalized = normalizePostgresType(t, params)
	}

	if isArray {
		normalized = normalized + "[]"
	}

	return normalized
}

func normalizePostgresType(baseType, params string) string {
	switch baseType {
	case "int", "int4", "integer", "serial", "serial4":
		return "integer"
	case "int8", "bigint", "bigserial", "serial8":
		return "bigint"
	case "int2", "smallint", "smallserial":
		return "smallint"
	case "bool", "boolean":
		return "boolean"
	case "varchar", "character varying":
		if params != "" {
			return "varchar(" + params + ")"
		}
		return "varchar"
	case "char", "character", "bpchar":
		if params != "" {
			return "char(" + params + ")"
		}
		return "char"
	case "text":
		return "text"
	case "float4", "real":
		return "real"
	case "float8", "double precision", "float":
		return "double precision"
	case "numeric", "decimal":
		if params != "" {
			return "numeric(" + params + ")"
		}
		return "numeric"
	case "timestamptz", "timestamp with time zone":
		if params != "" {
			return "timestamptz(" + params + ")"
		}
		return "timestamptz"
	case "timestamp", "timestamp without time zone":
		if params != "" {
			return "timestamp(" + params + ")"
		}
		return "timestamp"
	case "timetz", "time with time zone":
		return "timetz"
	case "time", "time without time zone":
		if params != "" {
			return "time(" + params + ")"
		}
		return "time"
	case "jsonb":
		return "jsonb"
	case "json":
		return "json"
	case "uuid":
		return "uuid"
	case "bytea":
		return "bytea"
	default:
		if params != "" {
			return baseType + "(" + params + ")"
		}
		return baseType
	}
}

func normalizeMySQLType(baseType, params string) string {
	switch baseType {
	case "int", "integer":
		return "int"
	case "tinyint":
		if params == "1" {
			return "boolean"
		}
		return "tinyint"
	case "bigint":
		return "bigint"
	case "smallint":
		return "smallint"
	case "varchar":
		if params != "" {
			return "varchar(" + params + ")"
		}
		return "varchar"
	case "char":
		if params != "" {
			return "char(" + params + ")"
		}
		return "char"
	case "datetime":
		return "datetime"
	case "timestamp":
		return "timestamp"
	case "json":
		return "json"
	default:
		if params != "" {
			return baseType + "(" + params + ")"
		}
		return baseType
	}
}

// NormalizeDefault cleans SQL default values (strips type casts, normalizes case).
func NormalizeDefault(rawDefault *string) *string {
	if rawDefault == nil {
		return nil
	}

	val := strings.TrimSpace(*rawDefault)
	if val == "" || strings.EqualFold(val, "null") {
		return nil
	}

	// Strip PostgreSQL type casts e.g. 'active'::character varying -> 'active'
	for pgCastRegex.MatchString(val) {
		val = pgCastRegex.ReplaceAllString(val, "")
		val = strings.TrimSpace(val)
	}

	if val == "" || strings.EqualFold(val, "null") {
		return nil
	}

	// Strip outer quotes if redundant or normalize boolean
	lower := strings.ToLower(val)
	if lower == "true" || lower == "'true'" || lower == "'t'" || lower == "1" {
		ret := "true"
		return &ret
	}
	if lower == "false" || lower == "'false'" || lower == "'f'" || lower == "0" {
		ret := "false"
		return &ret
	}

	// Standardize timestamp functions
	if lower == "now()" || lower == "current_timestamp" || lower == "current_timestamp()" {
		ret := "CURRENT_TIMESTAMP"
		return &ret
	}

	// If wrapped in parentheses like ((10)) -> 10
	for strings.HasPrefix(val, "(") && strings.HasSuffix(val, ")") {
		inner := strings.TrimSpace(val[1 : len(val)-1])
		if !strings.Contains(inner, "(") || strings.HasPrefix(inner, "(") {
			val = inner
		} else {
			break
		}
	}

	return &val
}

// TypesMatch checks if two types are semantically equivalent.
func TypesMatch(typeA, typeB string, dialect model.Dialect) bool {
	normA := NormalizeType(typeA, dialect)
	normB := NormalizeType(typeB, dialect)
	return strings.EqualFold(normA, normB)
}
