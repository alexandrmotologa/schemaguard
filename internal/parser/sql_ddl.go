package parser

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
)

var (
	commentSingleRegex = regexp.MustCompile(`--.*`)
	commentMultiRegex  = regexp.MustCompile(`/\*[\s\S]*?\*/`)
	createTableRegex   = regexp.MustCompile(`(?i)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?(?:["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\.)?["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s*\(([\s\S]+?)\)\s*;?`)
	createIndexRegex   = regexp.MustCompile(`(?i)CREATE\s+(UNIQUE\s+)?INDEX\s+(?:CONCURRENTLY\s+)?(?:IF\s+NOT\s+EXISTS\s+)?["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s+ON\s+(?:["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\.)?["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?(?:\s+USING\s+([a-zA-Z0-9_]+))?\s*\(([^)]+)\)(?:\s+WHERE\s+(.+?))?\s*;?`)
	createEnumRegex    = regexp.MustCompile(`(?i)CREATE\s+TYPE\s+(?:["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\.)?["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s+AS\s+ENUM\s*\(([^)]+)\)\s*;?`)
	alterTableConstraintRegex = regexp.MustCompile(`(?i)ALTER\s+TABLE\s+(?:["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\.)?["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s+ADD\s+CONSTRAINT\s+["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s+FOREIGN\s+KEY\s*\(([^)]+)\)\s*REFERENCES\s+["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s*\(([^)]+)\)(?:\s+ON\s+DELETE\s+([a-zA-Z\s]+?))?(?:\s+ON\s+UPDATE\s+([a-zA-Z\s]+?))?\s*;?`)
)

// ParseSQLDDL parses a string containing SQL DDL statements into a DatabaseSchema.
func ParseSQLDDL(ddl string, dialect model.Dialect) (*model.DatabaseSchema, error) {
	if dialect == "" {
		dialect = model.DialectPostgres
	}
	schema := model.NewDatabaseSchema(dialect, "ddl")

	// Strip comments
	cleaned := commentMultiRegex.ReplaceAllString(ddl, "")
	cleaned = commentSingleRegex.ReplaceAllString(cleaned, "")

	// 1. Parse ENUMs
	for _, match := range createEnumRegex.FindAllStringSubmatch(cleaned, -1) {
		schemaName := match[1]
		enumName := match[2]
		rawValues := match[3]

		values := make([]string, 0)
		for _, part := range strings.Split(rawValues, ",") {
			val := strings.TrimSpace(part)
			val = strings.Trim(val, "'\"")
			if val != "" {
				values = append(values, val)
			}
		}

		schema.Enums[enumName] = &model.Enum{
			Name:   enumName,
			Schema: schemaName,
			Values: values,
		}
	}

	// 2. Parse CREATE TABLE statements
	statements := splitStatements(cleaned)
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}

		// Check if statement is CREATE TABLE
		upperStmt := strings.ToUpper(stmt)
		if strings.HasPrefix(upperStmt, "CREATE TABLE") {
			openParen := strings.Index(stmt, "(")
			closeParen := strings.LastIndex(stmt, ")")
			if openParen != -1 && closeParen != -1 && closeParen > openParen {
				header := stmt[:openParen]
				body := stmt[openParen+1 : closeParen]

				headerParts := strings.Fields(header)
				// CREATE TABLE [IF NOT EXISTS] [schema.]table_name
				var fullTableName string
				if len(headerParts) >= 3 {
					fullTableName = headerParts[len(headerParts)-1]
				}

				var tableSchema, tableName string
				if strings.Contains(fullTableName, ".") {
					tParts := strings.Split(fullTableName, ".")
					tableSchema = cleanIdentifier(tParts[0])
					tableName = cleanIdentifier(tParts[1])
				} else {
					tableName = cleanIdentifier(fullTableName)
				}

				if tableName != "" {
					table := model.NewTable(tableName)
					if tableSchema != "" {
						table.Schema = tableSchema
					}
					if err := parseTableBody(table, body, dialect); err != nil {
						return nil, fmt.Errorf("error parsing table %s: %w", tableName, err)
					}
					schema.AddTable(table)
				}
			}
		} else if match := createIndexRegex.FindStringSubmatch(stmt); len(match) > 0 {
			isUnique := strings.TrimSpace(match[1]) != ""
			indexName := match[2]
			tableName := match[4]
			method := match[5]
			if method == "" {
				method = "btree"
			}
			rawCols := match[6]
			predicate := strings.TrimSpace(match[7])

			columns := parseColumnList(rawCols)
			table := schema.GetTable(tableName)
			if table == nil {
				table = model.NewTable(tableName)
				schema.AddTable(table)
			}
			table.Indexes[indexName] = &model.Index{
				Name:      indexName,
				TableName: tableName,
				Columns:   columns,
				IsUnique:  isUnique,
				Method:    strings.ToLower(method),
				Predicate: predicate,
			}
		} else if match := alterTableConstraintRegex.FindStringSubmatch(stmt); len(match) > 0 {
			tableName := match[2]
			conName := match[3]
			cols := parseColumnList(match[4])
			foreignTable := match[5]
			foreignCols := parseColumnList(match[6])
			onDelete := strings.ToUpper(strings.TrimSpace(match[7]))
			onUpdate := strings.ToUpper(strings.TrimSpace(match[8]))

			table := schema.GetTable(tableName)
			if table != nil {
				table.ForeignKeys[conName] = &model.ForeignKey{
					Name:           conName,
					Columns:        cols,
					ForeignTable:   foreignTable,
					ForeignColumns: foreignCols,
					OnDelete:       onDelete,
					OnUpdate:       onUpdate,
				}
			}
		}
	}

	return schema, nil
}

func parseTableBody(table *model.Table, body string, dialect model.Dialect) error {
	lines := splitTableLines(body)
	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}

		upper := strings.ToUpper(line)

		// Table-level PRIMARY KEY constraint
		if strings.HasPrefix(upper, "PRIMARY KEY") || strings.HasPrefix(upper, "CONSTRAINT ") && strings.Contains(upper, " PRIMARY KEY") {
			pkCols, pkName := extractKeyCols(line, "PRIMARY KEY")
			if pkName == "" {
				pkName = table.Name + "_pkey"
			}
			table.PrimaryKey = &model.PrimaryKey{
				Name:    pkName,
				Columns: pkCols,
			}
			continue
		}

		// Table-level UNIQUE constraint
		if strings.HasPrefix(upper, "UNIQUE") || strings.HasPrefix(upper, "CONSTRAINT ") && strings.Contains(upper, " UNIQUE") {
			uCols, uName := extractKeyCols(line, "UNIQUE")
			if uName == "" {
				uName = fmt.Sprintf("%s_%s_key", table.Name, strings.Join(uCols, "_"))
			}
			table.UniqueKeys[uName] = &model.UniqueKey{
				Name:    uName,
				Columns: uCols,
			}
			continue
		}

		// Table-level FOREIGN KEY constraint
		if strings.HasPrefix(upper, "FOREIGN KEY") || strings.HasPrefix(upper, "CONSTRAINT ") && strings.Contains(upper, " FOREIGN KEY") {
			fk := parseForeignKeyLine(line, table.Name)
			if fk != nil {
				table.ForeignKeys[fk.Name] = fk
			}
			continue
		}

		// Table-level CHECK constraint
		if strings.HasPrefix(upper, "CHECK") || strings.HasPrefix(upper, "CONSTRAINT ") && strings.Contains(upper, " CHECK") {
			chk := parseCheckLine(line, table.Name)
			if chk != nil {
				table.Checks[chk.Name] = chk
			}
			continue
		}

		// Otherwise, it's a Column definition
		col, inlinePk, inlineUnique, inlineFk, inlineCheck := parseColumnDefWithConstraints(line, table.Name, dialect)
		if col != nil {
			table.AddColumn(col)
			if inlinePk && table.PrimaryKey == nil {
				table.PrimaryKey = &model.PrimaryKey{
					Name:    table.Name + "_pkey",
					Columns: []string{col.Name},
				}
			}
			if inlineUnique {
				uName := fmt.Sprintf("%s_%s_key", table.Name, col.Name)
				table.UniqueKeys[uName] = &model.UniqueKey{
					Name:    uName,
					Columns: []string{col.Name},
				}
			}
			if inlineFk != nil {
				table.ForeignKeys[inlineFk.Name] = inlineFk
			}
			if inlineCheck != nil {
				table.Checks[inlineCheck.Name] = inlineCheck
			}
		}
	}
	return nil
}

func parseColumnDefWithConstraints(line, tableName string, dialect model.Dialect) (col *model.Column, isPk bool, isUnique bool, fk *model.ForeignKey, chk *model.CheckConstraint) {
	tokens := tokenizeLine(line)
	if len(tokens) < 2 {
		return nil, false, false, nil, nil
	}

	colName := cleanIdentifier(tokens[0])
	rawType := tokens[1]
	idx := 2

	// If type has parameters like varchar (255)
	if idx < len(tokens) && strings.HasPrefix(tokens[idx], "(") {
		rawType += tokens[idx]
		idx++
	}

	normType := NormalizeType(rawType, dialect)
	col = &model.Column{
		Name:       colName,
		DataType:   normType,
		RawType:    rawType,
		IsNullable: true, // Default in SQL unless NOT NULL specified
	}

	for idx < len(tokens) {
		tok := strings.ToUpper(tokens[idx])
		if tok == "NOT" && idx+1 < len(tokens) && strings.ToUpper(tokens[idx+1]) == "NULL" {
			col.IsNullable = false
			idx += 2
			continue
		}
		if tok == "NULL" {
			col.IsNullable = true
			idx++
			continue
		}
		if tok == "DEFAULT" && idx+1 < len(tokens) {
			defVal := tokens[idx+1]
			idx += 2
			col.DefaultValue = NormalizeDefault(&defVal)
			continue
		}
		if tok == "PRIMARY" && idx+1 < len(tokens) && strings.ToUpper(tokens[idx+1]) == "KEY" {
			col.IsNullable = false
			isPk = true
			idx += 2
			continue
		}
		if tok == "UNIQUE" {
			isUnique = true
			idx++
			continue
		}
		if tok == "REFERENCES" && idx+1 < len(tokens) {
			refPart := tokens[idx+1]
			idx += 2

			// target_table(col)
			refTable := refPart
			var refCols []string
			if pOpen := strings.Index(refPart, "("); pOpen != -1 {
				refTable = cleanIdentifier(refPart[:pOpen])
				pClose := strings.Index(refPart, ")")
				if pClose != -1 && pClose > pOpen {
					refCols = parseColumnList(refPart[pOpen+1 : pClose])
				}
			} else if idx < len(tokens) && strings.HasPrefix(tokens[idx], "(") {
				refCols = parseColumnList(strings.Trim(tokens[idx], "()"))
				idx++
			}

			var onDelete, onUpdate string
			for idx < len(tokens) {
				if strings.ToUpper(tokens[idx]) == "ON" && idx+2 < len(tokens) {
					actionType := strings.ToUpper(tokens[idx+1])
					actionVal := strings.ToUpper(tokens[idx+2])
					if actionType == "DELETE" {
						onDelete = actionVal
					} else if actionType == "UPDATE" {
						onUpdate = actionVal
					}
					idx += 3
				} else {
					break
				}
			}

			fk = &model.ForeignKey{
				Name:           fmt.Sprintf("%s_%s_fkey", tableName, colName),
				Columns:        []string{colName},
				ForeignTable:   refTable,
				ForeignColumns: refCols,
				OnDelete:       onDelete,
				OnUpdate:       onUpdate,
			}
			continue
		}
		if tok == "CHECK" && idx+1 < len(tokens) {
			chkClause := strings.Trim(tokens[idx+1], "()")
			chk = &model.CheckConstraint{
				Name:   fmt.Sprintf("%s_%s_check", tableName, colName),
				Clause: chkClause,
			}
			idx += 2
			continue
		}
		if tok == "AUTO_INCREMENT" {
			col.IsIdentity = true
			idx++
			continue
		}
		idx++
	}

	return col, isPk, isUnique, fk, chk
}

func parseForeignKeyLine(line, tableName string) *model.ForeignKey {
	fkRegex := regexp.MustCompile(`(?i)(?:CONSTRAINT\s+["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s+)?FOREIGN\s+KEY\s*\(([^)]+)\)\s*REFERENCES\s+["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s*\(([^)]+)\)(?:\s+ON\s+DELETE\s+([a-zA-Z\s]+?))?(?:\s+ON\s+UPDATE\s+([a-zA-Z\s]+?))?$`)
	match := fkRegex.FindStringSubmatch(line)
	if len(match) == 0 {
		return nil
	}
	name := match[1]
	cols := parseColumnList(match[2])
	refTable := match[3]
	refCols := parseColumnList(match[4])
	onDelete := strings.ToUpper(strings.TrimSpace(match[5]))
	onUpdate := strings.ToUpper(strings.TrimSpace(match[6]))

	if name == "" {
		name = fmt.Sprintf("%s_%s_fkey", tableName, strings.Join(cols, "_"))
	}
	return &model.ForeignKey{
		Name:           name,
		Columns:        cols,
		ForeignTable:   refTable,
		ForeignColumns: refCols,
		OnDelete:       onDelete,
		OnUpdate:       onUpdate,
	}
}

func parseCheckLine(line, tableName string) *model.CheckConstraint {
	chkRegex := regexp.MustCompile(`(?i)(?:CONSTRAINT\s+["` + "`" + `]?([a-zA-Z0-9_]+)["` + "`" + `]?\s+)?CHECK\s*\((.+)\)`)
	match := chkRegex.FindStringSubmatch(line)
	if len(match) == 0 {
		return nil
	}
	name := match[1]
	clause := strings.TrimSpace(match[2])
	if name == "" {
		name = fmt.Sprintf("%s_check", tableName)
	}
	return &model.CheckConstraint{
		Name:   name,
		Clause: clause,
	}
}

func extractKeyCols(line, keyword string) ([]string, string) {
	var name string
	upper := strings.ToUpper(line)
	if strings.Contains(upper, "CONSTRAINT") {
		parts := strings.Fields(line)
		for i, p := range parts {
			if strings.EqualFold(p, "CONSTRAINT") && i+1 < len(parts) {
				name = cleanIdentifier(parts[i+1])
				break
			}
		}
	}

	start := strings.Index(upper, keyword)
	if start != -1 {
		rest := line[start+len(keyword):]
		open := strings.Index(rest, "(")
		close := strings.Index(rest, ")")
		if open != -1 && close != -1 && close > open {
			colStr := rest[open+1 : close]
			return parseColumnList(colStr), name
		}
	}
	return nil, name
}

func parseColumnList(raw string) []string {
	parts := strings.Split(raw, ",")
	cols := make([]string, 0, len(parts))
	for _, p := range parts {
		col := cleanIdentifier(p)
		if col != "" {
			cols = append(cols, col)
		}
	}
	return cols
}

func cleanIdentifier(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "\"`[]'")
	return s
}

// splitStatements splits multi-statement SQL text respecting quotes and parentheses.
func splitStatements(sql string) []string {
	var stmts []string
	var cur strings.Builder
	inQuote := false
	var quoteChar rune

	for _, ch := range sql {
		if (ch == '\'' || ch == '"' || ch == '`') && (!inQuote || quoteChar == ch) {
			inQuote = !inQuote
			if inQuote {
				quoteChar = ch
			} else {
				quoteChar = 0
			}
		}
		if ch == ';' && !inQuote {
			stmts = append(stmts, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteRune(ch)
	}
	if cur.Len() > 0 && strings.TrimSpace(cur.String()) != "" {
		stmts = append(stmts, cur.String())
	}
	return stmts
}

// splitTableLines splits comma-separated items inside CREATE TABLE (...) without breaking inner parens.
func splitTableLines(body string) []string {
	var lines []string
	var cur strings.Builder
	parenDepth := 0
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
				parenDepth++
			} else if ch == ')' {
				parenDepth--
			} else if ch == ',' && parenDepth == 0 {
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

// tokenizeLine splits a single column/constraint definition line preserving parenthesized groups.
func tokenizeLine(line string) []string {
	var tokens []string
	var cur strings.Builder
	parenDepth := 0
	inQuote := false
	var quoteChar rune

	for _, ch := range line {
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
				parenDepth++
			} else if ch == ')' {
				parenDepth--
			} else if (ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r') && parenDepth == 0 {
				if cur.Len() > 0 {
					tokens = append(tokens, cur.String())
					cur.Reset()
				}
				continue
			}
		}
		cur.WriteRune(ch)
	}
	if cur.Len() > 0 {
		tokens = append(tokens, cur.String())
	}
	return tokens
}
