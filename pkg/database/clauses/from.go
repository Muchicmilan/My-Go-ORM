package clauses

import (
	"QueryBuilderLib/pkg/database/entity"
	"QueryBuilderLib/pkg/database/parser"
)

type From struct {
	Table string
}

func BuildFrom(model *entity.DatabaseEntity) (From, error) {
	metadata, err := parser.FetchTableMetadata(*model)
	if err != nil {
		return From{}, err
	}
	return From{Table: metadata.TableName}, nil
}
