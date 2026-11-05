package diff

import (
	"fmt"
	"sort"
	"strings"

	"github.com/alexandrmotologa/schemaguard/internal/model"
	"github.com/alexandrmotologa/schemaguard/internal/parser"
)

// Compare calculates the structural difference needed to migrate source into target.
func Compare(source, target *model.DatabaseSchema) *SchemaDiff {
	diff := &SchemaDiff{
		SourceDialect: source.Dialect,
		TargetDialect: target.Dialect,
		SourceName:    source.Name,
		TargetName:    target.Name,
		Changes:       make([]*SchemaChange, 0),
	}

	dialect := target.Dialect
	if dialect == "" {
		dialect = source.Dialect
	}
	if dialect == "" {
		dialect = model.DialectPostgres
	}

	// 1. Compare Enums
	diffEnums(source, target, diff)

	// 2. Compare Tables (Added, Dropped, Modified)
	sourceTables := source.SortedTableNames()
	targetTables := target.SortedTableNames()

	targetTableSet := make(map[string]*model.Table)
	for _, name := range targetTables {
		targetTableSet[name] = target.GetTable(name)
	}

	sourceTableSet := make(map[string]*model.Table)
	for _, name := range sourceTables {
		sourceTableSet[name] = source.GetTable(name)
	}

	// Tables in Target but not in Source -> ADD_TABLE
	for _, name := range targetTables {
		tTable := targetTableSet[name]
		if _, exists := sourceTableSet[name]; !exists {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:          GenerateID(ActionAddTable, name),
				Action:      ActionAddTable,
				TableName:   name,
				NewValue:    tTable,
				Description: fmt.Sprintf("Create table %q with %d columns", name, len(tTable.Columns)),
			})
			diff.Stats.TablesAdded++
		}
	}

	// Tables in Source but not in Target -> DROP_TABLE
	for _, name := range sourceTables {
		sTable := sourceTableSet[name]
		if _, exists := targetTableSet[name]; !exists {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:          GenerateID(ActionDropTable, name),
				Action:      ActionDropTable,
				TableName:   name,
				OldValue:    sTable,
				Description: fmt.Sprintf("Drop table %q", name),
			})
			diff.Stats.TablesDropped++
		}
	}

	// Tables existing in both -> diff columns, keys, and indexes
	for _, name := range sourceTables {
		sTable, sOk := sourceTableSet[name]
		tTable, tOk := targetTableSet[name]
		if sOk && tOk {
			diffTableStructure(sTable, tTable, dialect, diff)
		}
	}

	// 3. Audit missing foreign key indexes on target tables
	auditMissingFKIndexes(target, diff)

	// Sort changes deterministically
	SortChanges(diff.Changes)

	// Run safety classification
	ClassifySafety(diff)

	// Calculate statistics
	calculateStats(diff)

	return diff
}

func diffEnums(source, target *model.DatabaseSchema, diff *SchemaDiff) {
	for name, tEnum := range target.Enums {
		sEnum, exists := source.Enums[name]
		if !exists {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:          GenerateID(ActionAddEnumType, name),
				Action:      ActionAddEnumType,
				EnumName:    name,
				NewValue:    tEnum,
				Description: fmt.Sprintf("Create enum type %q with values (%s)", name, strings.Join(tEnum.Values, ", ")),
			})
		} else {
			// Check for newly added values
			sValSet := make(map[string]bool)
			for _, v := range sEnum.Values {
				sValSet[v] = true
			}
			for _, tv := range tEnum.Values {
				if !sValSet[tv] {
					diff.Changes = append(diff.Changes, &SchemaChange{
						ID:          GenerateID(ActionAddEnumValue, name, tv),
						Action:      ActionAddEnumValue,
						EnumName:    name,
						NewValue:    tv,
						Description: fmt.Sprintf("Add value %q to enum %q", tv, name),
					})
				}
			}
		}
	}

	for name, sEnum := range source.Enums {
		if _, exists := target.Enums[name]; !exists {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:          GenerateID(ActionDropEnumType, name),
				Action:      ActionDropEnumType,
				EnumName:    name,
				OldValue:    sEnum,
				Description: fmt.Sprintf("Drop enum type %q", name),
			})
		}
	}
}

func diffTableStructure(sTable, tTable *model.Table, dialect model.Dialect, diff *SchemaDiff) {
	tableName := sTable.Name

	// 1. Columns Added
	for _, colName := range tTable.ColumnOrder {
		tCol := tTable.Columns[colName]
		sCol := sTable.GetColumn(colName)
		if sCol == nil {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:          GenerateID(ActionAddColumn, tableName, colName),
				Action:      ActionAddColumn,
				TableName:   tableName,
				ColumnName:  colName,
				NewValue:    tCol,
				Description: fmt.Sprintf("Add column %q.%q (%s)", tableName, colName, tCol.DataType),
			})
			diff.Stats.ColumnsAdded++
		}
	}

	// 2. Columns Dropped
	for _, colName := range sTable.ColumnOrder {
		sCol := sTable.Columns[colName]
		tCol := tTable.GetColumn(colName)
		if tCol == nil {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:          GenerateID(ActionDropColumn, tableName, colName),
				Action:      ActionDropColumn,
				TableName:   tableName,
				ColumnName:  colName,
				OldValue:    sCol,
				Description: fmt.Sprintf("Drop column %q.%q (%s)", tableName, colName, sCol.DataType),
			})
			diff.Stats.ColumnsDropped++
		}
	}

	// 3. Columns Altered
	for _, colName := range sTable.ColumnOrder {
		sCol := sTable.Columns[colName]
		tCol := tTable.GetColumn(colName)
		if sCol != nil && tCol != nil {
			diffColumn(tableName, sCol, tCol, dialect, diff)
		}
	}

	// 4. Primary Key
	diffPrimaryKey(tableName, sTable.PrimaryKey, tTable.PrimaryKey, diff)

	// 5. Unique Constraints
	diffUniqueKeys(tableName, sTable.UniqueKeys, tTable.UniqueKeys, diff)

	// 6. Foreign Keys
	diffForeignKeys(tableName, sTable.ForeignKeys, tTable.ForeignKeys, diff)

	// 7. Indexes
	diffIndexes(tableName, sTable.Indexes, tTable.Indexes, diff)

	// 8. Check Constraints
	diffChecks(tableName, sTable.Checks, tTable.Checks, diff)
}

func diffColumn(tableName string, sCol, tCol *model.Column, dialect model.Dialect, diff *SchemaDiff) {
	colName := sCol.Name

	// Type modification
	if !parser.TypesMatch(sCol.DataType, tCol.DataType, dialect) {
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:          GenerateID(ActionAlterColType, tableName, colName),
			Action:      ActionAlterColType,
			TableName:   tableName,
			ColumnName:  colName,
			OldValue:    sCol.DataType,
			NewValue:    tCol.DataType,
			Description: fmt.Sprintf("Alter column %q.%q type from %s to %s", tableName, colName, sCol.DataType, tCol.DataType),
		})
		diff.Stats.ColumnsModified++
	}

	// Nullability
	if sCol.IsNullable && !tCol.IsNullable {
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:          GenerateID(ActionSetNotNull, tableName, colName),
			Action:      ActionSetNotNull,
			TableName:   tableName,
			ColumnName:  colName,
			NewValue:    tCol,
			Description: fmt.Sprintf("Set column %q.%q NOT NULL", tableName, colName),
		})
	} else if !sCol.IsNullable && tCol.IsNullable {
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:          GenerateID(ActionDropNotNull, tableName, colName),
			Action:      ActionDropNotNull,
			TableName:   tableName,
			ColumnName:  colName,
			OldValue:    sCol,
			Description: fmt.Sprintf("Drop NOT NULL from column %q.%q", tableName, colName),
		})
	}

	// Default values
	sDef := sCol.DefaultValue
	tDef := tCol.DefaultValue
	if sDef != nil && tDef == nil {
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:          GenerateID(ActionDropDefault, tableName, colName),
			Action:      ActionDropDefault,
			TableName:   tableName,
			ColumnName:  colName,
			OldValue:    *sDef,
			Description: fmt.Sprintf("Drop default from column %q.%q", tableName, colName),
		})
	} else if tDef != nil && (sDef == nil || *sDef != *tDef) {
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:          GenerateID(ActionSetDefault, tableName, colName),
			Action:      ActionSetDefault,
			TableName:   tableName,
			ColumnName:  colName,
			OldValue:    sDef,
			NewValue:    *tDef,
			Description: fmt.Sprintf("Set default for column %q.%q to %s", tableName, colName, *tDef),
		})
	}
}

func diffPrimaryKey(tableName string, sPk, tPk *model.PrimaryKey, diff *SchemaDiff) {
	if sPk == nil && tPk != nil {
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:             GenerateID(ActionAddPrimaryKey, tableName, tPk.Name),
			Action:         ActionAddPrimaryKey,
			TableName:      tableName,
			ConstraintName: tPk.Name,
			NewValue:       tPk,
			Description:    fmt.Sprintf("Add primary key on %q (%s)", tableName, strings.Join(tPk.Columns, ", ")),
		})
	} else if sPk != nil && tPk == nil {
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:             GenerateID(ActionDropPrimaryKey, tableName, sPk.Name),
			Action:         ActionDropPrimaryKey,
			TableName:      tableName,
			ConstraintName: sPk.Name,
			OldValue:       sPk,
			Description:    fmt.Sprintf("Drop primary key on %q", tableName),
		})
	} else if sPk != nil && tPk != nil && !sliceEquals(sPk.Columns, tPk.Columns) {
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:             GenerateID(ActionDropPrimaryKey, tableName, sPk.Name),
			Action:         ActionDropPrimaryKey,
			TableName:      tableName,
			ConstraintName: sPk.Name,
			OldValue:       sPk,
			Description:    fmt.Sprintf("Drop existing primary key on %q", tableName),
		})
		diff.Changes = append(diff.Changes, &SchemaChange{
			ID:             GenerateID(ActionAddPrimaryKey, tableName, tPk.Name),
			Action:         ActionAddPrimaryKey,
			TableName:      tableName,
			ConstraintName: tPk.Name,
			NewValue:       tPk,
			Description:    fmt.Sprintf("Add primary key on %q (%s)", tableName, strings.Join(tPk.Columns, ", ")),
		})
	}
}

func diffUniqueKeys(tableName string, sKeys, tKeys map[string]*model.UniqueKey, diff *SchemaDiff) {
	for name, tKey := range tKeys {
		sKey, exists := sKeys[name]
		if !exists || !sliceEquals(sKey.Columns, tKey.Columns) {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:             GenerateID(ActionAddUniqueKey, tableName, name),
				Action:         ActionAddUniqueKey,
				TableName:      tableName,
				ConstraintName: name,
				NewValue:       tKey,
				Description:    fmt.Sprintf("Add unique constraint %q on %q (%s)", name, tableName, strings.Join(tKey.Columns, ", ")),
			})
		}
	}
	for name, sKey := range sKeys {
		if _, exists := tKeys[name]; !exists {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:             GenerateID(ActionDropUniqueKey, tableName, name),
				Action:         ActionDropUniqueKey,
				TableName:      tableName,
				ConstraintName: name,
				OldValue:       sKey,
				Description:    fmt.Sprintf("Drop unique constraint %q on %q", name, tableName),
			})
		}
	}
}

func diffForeignKeys(tableName string, sFks, tFks map[string]*model.ForeignKey, diff *SchemaDiff) {
	for name, tFk := range tFks {
		sFk, exists := sFks[name]
		if !exists || sFk.ForeignTable != tFk.ForeignTable || !sliceEquals(sFk.Columns, tFk.Columns) {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:             GenerateID(ActionAddForeignKey, tableName, name),
				Action:         ActionAddForeignKey,
				TableName:      tableName,
				ConstraintName: name,
				NewValue:       tFk,
				Description:    fmt.Sprintf("Add foreign key %q on %q (%s) -> %q (%s)", name, tableName, strings.Join(tFk.Columns, ", "), tFk.ForeignTable, strings.Join(tFk.ForeignColumns, ", ")),
			})
		}
	}
	for name, sFk := range sFks {
		if _, exists := tFks[name]; !exists {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:             GenerateID(ActionDropForeignKey, tableName, name),
				Action:         ActionDropForeignKey,
				TableName:      tableName,
				ConstraintName: name,
				OldValue:       sFk,
				Description:    fmt.Sprintf("Drop foreign key %q from %q", name, tableName),
			})
		}
	}
}

func diffIndexes(tableName string, sIdxs, tIdxs map[string]*model.Index, diff *SchemaDiff) {
	for name, tIdx := range tIdxs {
		sIdx, exists := sIdxs[name]
		if !exists || !sliceEquals(sIdx.Columns, tIdx.Columns) || sIdx.IsUnique != tIdx.IsUnique {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:          GenerateID(ActionAddIndex, tableName, name),
				Action:      ActionAddIndex,
				TableName:   tableName,
				IndexName:   name,
				NewValue:    tIdx,
				Description: fmt.Sprintf("Add index %q on %q (%s)", name, tableName, strings.Join(tIdx.Columns, ", ")),
			})
		}
	}
	for name, sIdx := range sIdxs {
		if _, exists := tIdxs[name]; !exists {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:          GenerateID(ActionDropIndex, tableName, name),
				Action:      ActionDropIndex,
				TableName:   tableName,
				IndexName:   name,
				OldValue:    sIdx,
				Description: fmt.Sprintf("Drop index %q from %q", name, tableName),
			})
		}
	}
}

func diffChecks(tableName string, sChecks, tChecks map[string]*model.CheckConstraint, diff *SchemaDiff) {
	for name, tChk := range tChecks {
		sChk, exists := sChecks[name]
		if !exists || sChk.Clause != tChk.Clause {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:             GenerateID(ActionAddCheck, tableName, name),
				Action:         ActionAddCheck,
				TableName:      tableName,
				ConstraintName: name,
				NewValue:       tChk,
				Description:    fmt.Sprintf("Add check constraint %q on %q (%s)", name, tableName, tChk.Clause),
			})
		}
	}
	for name, sChk := range sChecks {
		if _, exists := tChecks[name]; !exists {
			diff.Changes = append(diff.Changes, &SchemaChange{
				ID:             GenerateID(ActionDropCheck, tableName, name),
				Action:         ActionDropCheck,
				TableName:      tableName,
				ConstraintName: name,
				OldValue:       sChk,
				Description:    fmt.Sprintf("Drop check constraint %q from %q", name, tableName),
			})
		}
	}
}

func auditMissingFKIndexes(target *model.DatabaseSchema, diff *SchemaDiff) {
	for _, tableName := range target.SortedTableNames() {
		table := target.GetTable(tableName)
		if table == nil {
			continue
		}
		for fkName, fk := range table.ForeignKeys {
			if len(fk.Columns) == 0 {
				continue
			}
			leadingCol := strings.ToLower(fk.Columns[0])
			hasIndex := false

			// Check normal indexes
			for _, idx := range table.Indexes {
				if len(idx.Columns) > 0 && strings.ToLower(idx.Columns[0]) == leadingCol {
					hasIndex = true
					break
				}
			}

			// Check primary key
			if !hasIndex && table.PrimaryKey != nil && len(table.PrimaryKey.Columns) > 0 {
				if strings.ToLower(table.PrimaryKey.Columns[0]) == leadingCol {
					hasIndex = true
				}
			}

			if !hasIndex {
				diff.Changes = append(diff.Changes, &SchemaChange{
					ID:             GenerateID(ActionMissingFKIndex, tableName, fkName),
					Action:         ActionMissingFKIndex,
					TableName:      tableName,
					ConstraintName: fkName,
					Severity:       SeverityWarning,
					Description:    fmt.Sprintf("Foreign key %q on %q (%s) has no supporting index", fkName, tableName, strings.Join(fk.Columns, ", ")),
					HazardReason:   fmt.Sprintf("Without an index on %q (%s), updating or deleting rows in referenced table %q will perform a sequential scan on %q, holding table locks.", tableName, strings.Join(fk.Columns, ", "), fk.ForeignTable, tableName),
					Remediation:    fmt.Sprintf("Add a supporting index: CREATE INDEX CONCURRENTLY idx_%s_%s ON %s (%s);", tableName, strings.Join(fk.Columns, "_"), tableName, strings.Join(fk.Columns, ", ")),
				})
			}
		}
	}
}

// SortChanges sorts changes deterministically in logical order.
func SortChanges(changes []*SchemaChange) {
	orderMap := map[ChangeAction]int{
		ActionAddEnumType:    10,
		ActionAddEnumValue:   15,
		ActionAddTable:       20,
		ActionAddColumn:      30,
		ActionAlterColType:   40,
		ActionDropDefault:    42,
		ActionSetDefault:     44,
		ActionDropNotNull:    46,
		ActionSetNotNull:     48,
		ActionAddPrimaryKey:  50,
		ActionAddUniqueKey:   52,
		ActionAddForeignKey:  54,
		ActionAddCheck:       56,
		ActionAddIndex:       60,
		ActionMissingFKIndex: 65,
		ActionDropIndex:      70,
		ActionDropCheck:      72,
		ActionDropForeignKey: 74,
		ActionDropUniqueKey:  76,
		ActionDropPrimaryKey: 78,
		ActionDropColumn:     80,
		ActionDropTable:      90,
		ActionDropEnumType:   95,
	}

	sort.SliceStable(changes, func(i, j int) bool {
		oi := orderMap[changes[i].Action]
		oj := orderMap[changes[j].Action]
		if oi != oj {
			return oi < oj
		}
		if changes[i].TableName != changes[j].TableName {
			return changes[i].TableName < changes[j].TableName
		}
		return changes[i].ID < changes[j].ID
	})
}

func calculateStats(diff *SchemaDiff) {
	diff.Stats.TotalChanges = len(diff.Changes)
	for _, c := range diff.Changes {
		switch c.Severity {
		case SeverityCritical:
			diff.Stats.CriticalCount++
		case SeverityHighLock:
			diff.Stats.HighLockCount++
		case SeverityWarning:
			diff.Stats.WarningCount++
		case SeveritySafe:
			diff.Stats.SafeCount++
		}
	}
}

func sliceEquals(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !strings.EqualFold(a[i], b[i]) {
			return false
		}
	}
	return true
}
