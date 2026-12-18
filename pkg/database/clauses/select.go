package clauses

import (
	"QueryBuilderLib/pkg/database/entity"
	"QueryBuilderLib/pkg/database/parser"
	"QueryBuilderLib/pkg/database/utils/table"
)

// Builds the SELECT [] part of the query
type Select struct {
	SelectColumns []string
}

func BuildSelect(models []entity.DatabaseEntity, fields ...any) (Select, error) {
	var s Select
	mappings, _ := parser.MultiFetchColumnNames(models, fields...)
	for k, v := range mappings {
		var columns []string
		for i := range models {
			if k == models[i] {
				columns = append(columns, table.BindModelToColumns(models[i], v)...)
			}
		}
		s.SelectColumns = append(s.SelectColumns, columns...)
	}
	return s, nil
}
