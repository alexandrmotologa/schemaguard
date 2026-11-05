package parser

import (
	"bufio"
	"regexp"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

var (
	modelBlockRegex = regexp.MustCompile(`(?s)model\s+([a-zA-Z0-9_]+)\s*\{([^}]+)\}`)
	enumBlockRegex  = regexp.MustCompile(`(?s)enum\s+([a-zA-Z0-9_]+)\s*\{([^}]+)\}`)
	providerRegex   = regexp.MustCompile(`provider\s*=\s*["']([^"']+)["']`)
	relationRegex   = regexp.MustCompile(`@relation\s*\(\s*(?:name\s*:\s*["'][^"']+["']\s*,\s*)?fields\s*:\s*\[([^\]]+)\]\s*,\s*references\s*:\s*\[([^\]]+)\](?:\s*,\s*onDelete\s*:\s*([a-zA-Z]+))?(?:\s*,\s*onUpdate\s*:\s*([a-zA-Z]+))?`)
	attrIdRegex     = regexp.MustCompile(`@@id\s*\(\s*\[([^\]]+)\]\s*\)`)
	attrUniqueRegex = regexp.MustCompile(`@@unique\s*\(\s*\[([^\]]+)\]\s*\)`)
	attrIndexRegex  = regexp.MustCompile(`@@index\s*\(\s*\[([^\]]+)\]\s*\)`)
	attrMapRegex    = regexp.MustCompile(`@@map\s*\(\s*["']([^"']+)["']\s*\)`)
	fieldMapRegex   = regexp.MustCompile(`@map\s*\(\s*["']([^"']+)["']\s*\)`)
	defaultRegex    = regexp.MustCompile(`@default\s*\(([^)]+)\)`)
)

// ParsePrisma parses a schema.prisma file content into a DatabaseSchema.
func ParsePrisma(content string) (*model.DatabaseSchema, error) {
	dialect := model.DialectPostgres
	if match := providerRegex.FindStringSubmatch(content); len(match) > 1 {
		p := strings.ToLower(match[1])
		if p == "mysql" {
			dialect = model.DialectMySQL
		}
	}

	schema := model.NewDatabaseSchema(dialect, "prisma")

	// 1. Parse Enums
	for _, match := range enumBlockRegex.FindAllStringSubmatch(content, -1) {
		enumName := match[1]
		body := match[2]

		values := make([]string, 0)
		scanner := bufio.NewScanner(strings.NewReader(body))
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "//") {
				continue
			}
			val := strings.Fields(line)[0]
			values = append(values, val)
		}

		schema.Enums[enumName] = &model.Enum{
			Name:   enumName,
			Schema: "public",
			Values: values,
		}
	}

	// First pass: collect model names to differentiate relation fields from real scalar columns
	knownModels := make(map[string]bool)
	for _, match := range modelBlockRegex.FindAllStringSubmatch(content, -1) {
		knownModels[match[1]] = true
	}

	// 2. Parse Models
	for _, match := range modelBlockRegex.FindAllStringSubmatch(content, -1) {
		modelName := match[1]
		body := match[2]

		tableName := modelName
		if mapMatch := attrMapRegex.FindStringSubmatch(body); len(mapMatch) > 1 {
			tableName = mapMatch[1]
		}

		table := model.NewTable(tableName)

		var pkCols []string

		// Check for composite @@id
		if compIdMatch := attrIdRegex.FindStringSubmatch(body); len(compIdMatch) > 1 {
			pkCols = parseColumnList(compIdMatch[1])
		}

		// Check for composite @@unique
		for _, uMatch := range attrUniqueRegex.FindAllStringSubmatch(body, -1) {
			uCols := parseColumnList(uMatch[1])
			uName := tableName + "_" + strings.Join(uCols, "_") + "_key"
			table.UniqueKeys[uName] = &model.UniqueKey{
				Name:    uName,
				Columns: uCols,
			}
		}

		// Check for @@index
		for _, idxMatch := range attrIndexRegex.FindAllStringSubmatch(body, -1) {
			idxCols := parseColumnList(idxMatch[1])
			idxName := tableName + "_" + strings.Join(idxCols, "_") + "_idx"
			table.Indexes[idxName] = &model.Index{
				Name:      idxName,
				TableName: tableName,
				Columns:   idxCols,
				IsUnique:  false,
				Method:    "btree",
			}
		}

		scanner := bufio.NewScanner(strings.NewReader(body))
		for scanner.Scan() {
			rawLine := strings.TrimSpace(scanner.Text())
			if rawLine == "" || strings.HasPrefix(rawLine, "//") || strings.HasPrefix(rawLine, "@@") {
				continue
			}

			// Check for @relation attributes
			if relMatch := relationRegex.FindStringSubmatch(rawLine); len(relMatch) > 0 {
				fields := parseColumnList(relMatch[1])
				refs := parseColumnList(relMatch[2])
				onDelete := strings.ToUpper(strings.TrimSpace(relMatch[3]))
				onUpdate := strings.ToUpper(strings.TrimSpace(relMatch[4]))

				// Determine referenced model
				parts := strings.Fields(rawLine)
				if len(parts) >= 2 {
					refModel := strings.TrimSuffix(parts[1], "?")
					refModel = strings.TrimSuffix(refModel, "[]")

					fkName := tableName + "_" + strings.Join(fields, "_") + "_fkey"
					table.ForeignKeys[fkName] = &model.ForeignKey{
						Name:           fkName,
						Columns:        fields,
						ForeignTable:   refModel,
						ForeignColumns: refs,
						OnDelete:       onDelete,
						OnUpdate:       onUpdate,
					}
				}
				continue
			}

			parts := strings.Fields(rawLine)
			if len(parts) < 2 {
				continue
			}

			fieldName := parts[0]
			rawType := parts[1]

			// Strip list marker
			isList := strings.HasSuffix(rawType, "[]")
			cleanType := strings.TrimSuffix(rawType, "[]")
			isNullable := strings.HasSuffix(cleanType, "?")
			baseType := strings.TrimSuffix(cleanType, "?")

			// If it's another known model, it's a relation navigation property, not a database column
			if knownModels[baseType] {
				continue
			}

			if isList {
				// Scalar list (array)
				baseType = baseType + "[]"
			}

			colName := fieldName
			if fMap := fieldMapRegex.FindStringSubmatch(rawLine); len(fMap) > 1 {
				colName = fMap[1]
			}

			mappedType := mapPrismaType(baseType, dialect, schema.Enums)
			normType := NormalizeType(mappedType, dialect)

			col := &model.Column{
				Name:       colName,
				DataType:   normType,
				RawType:    mappedType,
				IsNullable: isNullable,
			}

			// Check @id
			if strings.Contains(rawLine, "@id") {
				col.IsNullable = false
				pkCols = append(pkCols, colName)
			}

			// Check @unique
			if strings.Contains(rawLine, "@unique") {
				uName := tableName + "_" + colName + "_key"
				table.UniqueKeys[uName] = &model.UniqueKey{
					Name:    uName,
					Columns: []string{colName},
				}
			}

			// Check @default
			if defMatch := defaultRegex.FindStringSubmatch(rawLine); len(defMatch) > 1 {
				defExpr := strings.TrimSpace(defMatch[1])
				if defExpr == "autoincrement()" {
					col.IsIdentity = true
				} else if defExpr == "now()" {
					cur := "CURRENT_TIMESTAMP"
					col.DefaultValue = &cur
				} else {
					col.DefaultValue = NormalizeDefault(&defExpr)
				}
			}

			table.AddColumn(col)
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

func mapPrismaType(prismaType string, dialect model.Dialect, enums map[string]*model.Enum) string {
	isArray := strings.HasSuffix(prismaType, "[]")
	base := strings.TrimSuffix(prismaType, "[]")

	var mapped string
	switch base {
	case "Int":
		mapped = "integer"
	case "BigInt":
		mapped = "bigint"
	case "SmallInt":
		mapped = "smallint"
	case "String":
		mapped = "text"
	case "Boolean":
		mapped = "boolean"
	case "DateTime":
		if dialect == model.DialectMySQL {
			mapped = "datetime"
		} else {
			mapped = "timestamptz"
		}
	case "Json":
		if dialect == model.DialectMySQL {
			mapped = "json"
		} else {
			mapped = "jsonb"
		}
	case "Decimal":
		mapped = "numeric"
	case "Float":
		mapped = "double precision"
	case "Bytes":
		if dialect == model.DialectMySQL {
			mapped = "blob"
		} else {
			mapped = "bytea"
		}
	default:
		// Check if it's a declared enum
		if _, ok := enums[base]; ok {
			mapped = base
		} else {
			mapped = "text"
		}
	}

	if isArray && dialect == model.DialectPostgres {
		mapped += "[]"
	}
	return mapped
}
