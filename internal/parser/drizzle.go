package parser

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

var (
	drizzleTableRegex = regexp.MustCompile(`(?s)(?:export\s+const\s+[a-zA-Z0-9_]+\s*=\s*)?(pgTable|mysqlTable)\s*\(\s*['"]([a-zA-Z0-9_]+)['"]\s*,\s*\{([^}]+)\}`)
	drizzleEnumRegex  = regexp.MustCompile(`(?:export\s+const\s+[a-zA-Z0-9_]+\s*=\s*)?pgEnum\s*\(\s*['"]([a-zA-Z0-9_]+)['"]\s*,\s*\[([^\]]+)\]\s*\)`)
	drizzleLengthRegex = regexp.MustCompile(`length\s*:\s*([0-9]+)`)
	drizzlePrecisionRegex = regexp.MustCompile(`precision\s*:\s*([0-9]+)(?:\s*,\s*scale\s*:\s*([0-9]+))?`)
	drizzleRefRegex   = regexp.MustCompile(`\.references\s*\(\s*\(\)\s*=>\s*([a-zA-Z0-9_]+)\.([a-zA-Z0-9_]+)(?:\s*,\s*\{([^}]+)\})?\s*\)`)
	drizzleDeleteRegex = regexp.MustCompile(`onDelete\s*:\s*['"]([a-zA-Z\s]+)['"]`)
	drizzleUpdateRegex = regexp.MustCompile(`onUpdate\s*:\s*['"]([a-zA-Z\s]+)['"]`)
	drizzleDefaultRegex = regexp.MustCompile(`\.default\s*\(([^)]+)\)`)
)

// ParseDrizzle parses a TypeScript Drizzle ORM schema file into a DatabaseSchema model.
func ParseDrizzle(content string) (*model.DatabaseSchema, error) {
	dialect := model.DialectPostgres
	if strings.Contains(content, "mysqlTable") {
		dialect = model.DialectMySQL
	}

	schema := model.NewDatabaseSchema(dialect, "drizzle")

	// 1. Parse Enums
	for _, match := range drizzleEnumRegex.FindAllStringSubmatch(content, -1) {
		enumName := match[1]
		rawVals := match[2]

		values := make([]string, 0)
		for _, part := range strings.Split(rawVals, ",") {
			val := strings.TrimSpace(part)
			val = strings.Trim(val, "'\"`")
			if val != "" {
				values = append(values, val)
			}
		}

		schema.Enums[enumName] = &model.Enum{
			Name:   enumName,
			Schema: "public",
			Values: values,
		}
	}

	// 2. Parse Tables with balanced brace extraction
	tableCallPattern := regexp.MustCompile(`(pgTable|mysqlTable)\s*\(\s*['"]([a-zA-Z0-9_]+)['"]\s*,\s*\{`)
	indices := tableCallPattern.FindAllStringSubmatchIndex(content, -1)

	for _, idx := range indices {
		helperName := content[idx[2]:idx[3]]
		tableName := content[idx[4]:idx[5]]
		bodyStart := idx[1] - 1 // points to '{'

		body, _ := extractBalancedBraces(content[bodyStart:])
		if body == "" {
			continue
		}

		tableDialect := model.DialectPostgres
		if helperName == "mysqlTable" {
			tableDialect = model.DialectMySQL
		}

		table := model.NewTable(tableName)
		var pkCols []string

		lines := splitDrizzleLines(body)
		for _, rawLine := range lines {
			line := strings.TrimSpace(rawLine)
			if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "/*") {
				continue
			}

			colonIdx := strings.Index(line, ":")
			if colonIdx == -1 {
				continue
			}

			fieldDef := strings.TrimSpace(line[colonIdx+1:])
			col, isPk, fk := parseDrizzleColumn(fieldDef, tableName, tableDialect, schema.Enums)
			if col != nil {
				table.AddColumn(col)
				if isPk {
					pkCols = append(pkCols, col.Name)
				}
				if fk != nil {
					table.ForeignKeys[fk.Name] = fk
				}
			}
		}

		if len(pkCols) > 0 {
			table.PrimaryKey = &model.PrimaryKey{
				Name:    tableName + "_pkey",
				Columns: pkCols,
			}
		}

		schema.AddTable(table)
	}

	return schema, nil
}

// extractBalancedBraces extracts content inside matching outer braces { ... }.
func extractBalancedBraces(src string) (string, int) {
	if !strings.HasPrefix(src, "{") {
		return "", -1
	}

	depth := 0
	inQuote := false
	var quoteChar rune

	for i, ch := range src {
		if (ch == '\'' || ch == '"' || ch == '`') && (!inQuote || quoteChar == ch) {
			inQuote = !inQuote
			if inQuote {
				quoteChar = ch
			} else {
				quoteChar = 0
			}
		}

		if !inQuote {
			if ch == '{' {
				depth++
			} else if ch == '}' {
				depth--
				if depth == 0 {
					return src[1:i], i + 1
				}
			}
		}
	}
	return "", -1
}

// splitDrizzleLines splits top-level comma-separated fields in a Drizzle table definition.
func splitDrizzleLines(body string) []string {
	var lines []string
	var cur strings.Builder
	depthParen := 0
	depthBrace := 0
	inQuote := false
	var quoteChar rune

	for _, ch := range body {
		if (ch == '\'' || ch == '"' || ch == '`') && (!inQuote || quoteChar == ch) {
			inQuote = !inQuote
			if inQuote {
				quoteChar = ch
			} else {
				quoteChar = 0
			}
		}

		if !inQuote {
			if ch == '(' {
				depthParen++
			} else if ch == ')' {
				depthParen--
			} else if ch == '{' {
				depthBrace++
			} else if ch == '}' {
				depthBrace--
			} else if ch == ',' && depthParen == 0 && depthBrace == 0 {
				lines = append(lines, cur.String())
				cur.Reset()
				continue
			}
		}
		cur.WriteRune(ch)
	}
	if cur.Len() > 0 && strings.TrimSpace(cur.String()) != "" {
		lines = append(lines, cur.String())
	}
	return lines
}

func parseDrizzleColumn(fieldDef, tableName string, dialect model.Dialect, enums map[string]*model.Enum) (*model.Column, bool, *model.ForeignKey) {
	// Match helper('col_name', { ... })
	callRegex := regexp.MustCompile(`^([a-zA-Z0-9_]+)\s*\(\s*['"]([a-zA-Z0-9_]+)['"](?:\s*,\s*\{([^}]+)\})?\s*\)`)
	match := callRegex.FindStringSubmatch(fieldDef)
	if len(match) == 0 {
		return nil, false, nil
	}

	helper := strings.ToLower(match[1])
	colName := match[2]
	opts := match[3]

	// Determine data type
	dataType := mapDrizzleHelperToType(helper, opts, dialect, enums)
	normType := NormalizeType(dataType, dialect)

	isPk := strings.Contains(fieldDef, ".primaryKey()")
	isNotNull := strings.Contains(fieldDef, ".notNull()") || isPk
	isIdentity := helper == "serial" || helper == "bigserial" || helper == "smallserial"

	col := &model.Column{
		Name:       colName,
		DataType:   normType,
		RawType:    dataType,
		IsNullable: !isNotNull,
		IsIdentity: isIdentity,
	}

	// Default value
	if strings.Contains(fieldDef, ".defaultNow()") {
		cur := "CURRENT_TIMESTAMP"
		col.DefaultValue = &cur
	} else if defMatch := drizzleDefaultRegex.FindStringSubmatch(fieldDef); len(defMatch) > 1 {
		defVal := strings.TrimSpace(defMatch[1])
		defVal = strings.Trim(defVal, "'\"`")
		col.DefaultValue = NormalizeDefault(&defVal)
	}

	// Foreign Key
	var fk *model.ForeignKey
	if refMatch := drizzleRefRegex.FindStringSubmatch(fieldDef); len(refMatch) > 0 {
		refTable := refMatch[1]
		refCol := refMatch[2]
		extraOpts := refMatch[3]

		onDelete := "NO ACTION"
		if delMatch := drizzleDeleteRegex.FindStringSubmatch(extraOpts); len(delMatch) > 1 {
			onDelete = strings.ToUpper(delMatch[1])
		}

		onUpdate := "NO ACTION"
		if updMatch := drizzleUpdateRegex.FindStringSubmatch(extraOpts); len(updMatch) > 1 {
			onUpdate = strings.ToUpper(updMatch[1])
		}

		fkName := fmt.Sprintf("%s_%s_fkey", tableName, colName)
		fk = &model.ForeignKey{
			Name:           fkName,
			Columns:        []string{colName},
			ForeignTable:   refTable,
			ForeignColumns: []string{refCol},
			OnDelete:       onDelete,
			OnUpdate:       onUpdate,
		}
	}

	return col, isPk, fk
}

func mapDrizzleHelperToType(helper, opts string, dialect model.Dialect, enums map[string]*model.Enum) string {
	switch helper {
	case "serial":
		return "integer"
	case "bigserial":
		return "bigint"
	case "smallserial":
		return "smallint"
	case "integer", "int":
		return "integer"
	case "bigint":
		return "bigint"
	case "smallint":
		return "smallint"
	case "text":
		return "text"
	case "varchar":
		if lengthMatch := drizzleLengthRegex.FindStringSubmatch(opts); len(lengthMatch) > 1 {
			return fmt.Sprintf("varchar(%s)", lengthMatch[1])
		}
		return "varchar(255)"
	case "char":
		if lengthMatch := drizzleLengthRegex.FindStringSubmatch(opts); len(lengthMatch) > 1 {
			return fmt.Sprintf("char(%s)", lengthMatch[1])
		}
		return "char(1)"
	case "boolean":
		return "boolean"
	case "timestamp":
		if dialect == model.DialectMySQL {
			return "datetime"
		}
		if strings.Contains(opts, "withTimezone: true") {
			return "timestamptz"
		}
		return "timestamp"
	case "date":
		return "date"
	case "json":
		return "json"
	case "jsonb":
		return "jsonb"
	case "numeric", "decimal":
		if pMatch := drizzlePrecisionRegex.FindStringSubmatch(opts); len(pMatch) > 1 {
			prec := pMatch[1]
			scale := "0"
			if len(pMatch) > 2 && pMatch[2] != "" {
				scale = pMatch[2]
			}
			return fmt.Sprintf("numeric(%s, %s)", prec, scale)
		}
		return "numeric"
	case "uuid":
		return "uuid"
	default:
		// Check if it corresponds to a defined enum
		for name := range enums {
			if strings.EqualFold(name, helper) {
				return name
			}
		}
		return "text"
	}
}
