package main

import (
	"QueryBuilderLib/model"
	"QueryBuilderLib/pkg/database/clauses"
	"QueryBuilderLib/pkg/database/condition"
	"QueryBuilderLib/pkg/database/entity"
	"QueryBuilderLib/pkg/database/parser"
	"QueryBuilderLib/pkg/database/query"
	"fmt"
)

func main() {
	user := model.User{
		Id:        1,
		Name:      "John",
		Email:     "",
		Age:       25,
		Role:      "admin",
		IsActive:  true,
		CreatedAt: "2022-01-01",
	}

	order := model.Order{
		Id:   1,
		Name: "Order 1",
	}

	var arg []entity.DatabaseEntity

	arg = append(arg, &user, &order)

	whereCond := clauses.InitWhere(condition.BuildPredicates(&user, &user.Name, "John", condition.EQUALS).
		And(&order, &order.Id, 2, condition.EQUALS)).
		AppendAnd(condition.BuildPredicates(&user, &user.Age, 25, condition.EQUALS).
			Or(&order, &order.Name, "Order 1", condition.EQUALS))

	sql := (&query.Builder{}).
		Init(&user, &order).
		Select(&user.Id, &user.Name, &order.Id, &order.Name).
		From(&user).
		Where(*whereCond).
		BuildStatement()

	fmt.Println(sql)

	tableData, _ := parser.FetchTableMetadata(&user)
	fmt.Println(tableData)

}
