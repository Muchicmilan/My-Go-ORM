package table

import (
	"QueryBuilderLib/pkg/database/entity"
	"QueryBuilderLib/pkg/database/parser"
)

func BindTableToColumns(table string, column []string) []string {
	var ret []string
	for i := range column {
		ret = append(ret, table+"."+column[i])
	}
	return ret
}

func BindModelToColumns(model entity.DatabaseEntity, column []string) []string {
	var ret []string
	metadata, _ := parser.FetchTableMetadata(model)
	for i := range column {
		ret = append(ret, metadata.TableName+"."+column[i])
	}
	return ret
}
