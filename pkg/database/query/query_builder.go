package query

import (
	"QueryBuilderLib/pkg/database/clauses"
	"QueryBuilderLib/pkg/database/condition"
	"QueryBuilderLib/pkg/database/entity"
	"QueryBuilderLib/pkg/database/parser"
	"slices"
)

type Builder struct {
	model      []entity.DatabaseEntity
	selectAttr []string
	fromAttr   string
	whereAttr  []string
	tableNames []string
}

type BuilderI interface {
	Init(...entity.DatabaseEntity) Builder
	Select(fields ...any) Builder
	From(databaseEntity entity.DatabaseEntity) Builder
	Where(field any, operation condition.Operation, value any) Builder
	AppendToWhere(conditions []condition.Condition)
	BuildStatement() SqlStatement
}

func (qb *Builder) Init(models ...entity.DatabaseEntity) *Builder {
	qb.model = models
	var tableNames []string
	for i := range models {
		metaData, err := parser.FetchTableMetadata(models[i])
		if err != nil {
			panic(err)
		}
		tableNames = append(tableNames, metaData.TableName)
	}
	qb.tableNames = tableNames
	return qb
}

func (qb *Builder) Select(fields ...any) *Builder {
	selectAttr, err := clauses.BuildSelect(qb.model, fields...)
	if err != nil {
		panic(err)
	}
	qb.selectAttr = selectAttr.SelectColumns
	return qb
}

func (qb *Builder) From(model entity.DatabaseEntity) *Builder {
	if !slices.Contains(qb.model, model) {
		panic("QueryBuilder: model not found in query")
	}
	fromAttr, err := clauses.BuildFrom(&model)
	if err != nil {
		panic(err)
	}
	qb.fromAttr = fromAttr.Table
	return qb
}

func (qb *Builder) Where(where clauses.WhereStatement) *Builder {
	whereAttr, err := where.BuildWhere()
	if err != nil {
		panic(err)
	}
	qb.whereAttr = whereAttr
	return qb
}

func (qb *Builder) BuildStatement() string {
	ret, err := SqlStatement.TranslateToSql(newSqlStatement(*qb))
	if err != nil {
		panic(err)
	}
	return ret
}
