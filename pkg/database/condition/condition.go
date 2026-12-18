package condition

import (
	"QueryBuilderLib/pkg/database/entity"
	"QueryBuilderLib/pkg/database/parser"
	"QueryBuilderLib/pkg/database/utils/table"
	"errors"
	"fmt"
	"reflect"
)

type Predicate struct {
	Column           string
	Operand          Operation
	Value            any
	BindingOperation MultiConditionOperation
}

type GroupedPredicate struct {
	Predicates       []Predicate
	BindingOperation MultiConditionOperation
}

func (g *GroupedPredicate) And(databaseEntity entity.DatabaseEntity, field any, value any, operation Operation) GroupedPredicate {
	columnVal, err := getColumn(databaseEntity, field, value)
	if err != nil {
		_ = fmt.Errorf("predicate: %v", err)
		return GroupedPredicate{}
	}

	predicate := Predicate{
		Column:           columnVal,
		Operand:          operation,
		Value:            value,
		BindingOperation: AND,
	}
	g.Predicates = append(g.Predicates, predicate)
	return *g
}

func (g *GroupedPredicate) Or(databaseEntity entity.DatabaseEntity, field any, value any, operation Operation) GroupedPredicate {
	columnVal, err := getColumn(databaseEntity, field, value)
	if err != nil {
		_ = fmt.Errorf("predicate: %v", err)
		return GroupedPredicate{}
	}

	predicate := Predicate{
		Column:           columnVal,
		Operand:          operation,
		Value:            value,
		BindingOperation: OR,
	}
	g.Predicates = append(g.Predicates, predicate)
	return *g
}

func BuildPredicates(databaseEntity entity.DatabaseEntity, field any, value any, operation Operation) *GroupedPredicate {
	columnVal, err := getColumn(databaseEntity, field, value)
	if err != nil {
		_ = fmt.Errorf("predicate: %v", err)
		return &GroupedPredicate{}
	}

	predicate := Predicate{
		Column:           columnVal,
		Operand:          operation,
		Value:            value,
		BindingOperation: WHERE_START,
	}
	return &GroupedPredicate{Predicates: []Predicate{predicate}}
}

type Condition interface {
	And(databaseEntity entity.DatabaseEntity, field any, value any, operation Operation) GroupedPredicate
	Or(databaseEntity entity.DatabaseEntity, field any, value any, operation Operation) GroupedPredicate
}

func validateFieldType(field any, value any) error {
	comparableField := field
	val := reflect.ValueOf(field)
	if val.Kind() == reflect.Ptr {
		comparableField = val.Elem().Interface()
	}
	if reflect.TypeOf(value) != reflect.TypeOf(comparableField) {
		return errors.New("WhereClause: value must be of the same type as field")
	}
	return nil
}

func getColumn(databaseEntity entity.DatabaseEntity, field any, value any) (string, error) {
	if err := validateFieldType(field, value); err != nil {
		return "", err
	}
	column, err := parser.FetchColumnNamesWithoutMetadata(&databaseEntity, field)
	if err != nil {
		return "", err
	}
	if len(column) == 0 || len(column) > 1 {
		return "", errors.New("predicate: no columns found")
	}
	columnVal := table.BindModelToColumns(databaseEntity, column)[0]
	return columnVal, nil
}
