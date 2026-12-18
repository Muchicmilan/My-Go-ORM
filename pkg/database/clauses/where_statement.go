package clauses

import (
	"QueryBuilderLib/pkg/database/condition"
	"errors"
	"fmt"
	"strconv"
)

type WhereStatement struct {
	Conditions []condition.GroupedPredicate
}

func InitWhere(predicates condition.GroupedPredicate) *WhereStatement {
	return &WhereStatement{Conditions: []condition.GroupedPredicate{predicates}}
}

func (w *WhereStatement) AppendAnd(predicates condition.GroupedPredicate) *WhereStatement {
	predicates.BindingOperation = condition.AND
	w.Conditions = append(w.Conditions, predicates)
	return w
}

func (w *WhereStatement) AppendOr(predicates condition.GroupedPredicate) *WhereStatement {
	predicates.BindingOperation = condition.OR
	w.Conditions = append(w.Conditions, predicates)
	return w
}

func (w *WhereStatement) BuildWhere() ([]string, error) {
	var whereClauses []string
	var currentVar = 1
	if len(w.Conditions) < 0 {
		return []string{}, errors.New("WhereStatement: no conditions found")
	}
	for i := range w.Conditions {
		conditionString := "(\n"
		for j := range w.Conditions[i].Predicates {
			cond := w.Conditions[i].Predicates[j]
			conditionString += cond.Column + " " + string(cond.Operand) + " " + "$" + strconv.Itoa(currentVar)
			currentVar++
			if j != len(w.Conditions[i].Predicates)-1 {
				conditionString += " " + string(w.Conditions[i].Predicates[j+1].BindingOperation) + "\n"
			}
		}
		conditionString += ")"
		if i != len(w.Conditions)-1 {
			conditionString += " " + string(w.Conditions[i+1].BindingOperation) + "\n"
		}
		whereClauses = append(whereClauses, conditionString)
	}
	return whereClauses, nil
}

func valueToString(value any) (string, error) {
	switch value.(type) {
	case string:
		var str = "'" + value.(string) + "'"
		return str, nil
	case int:
		var intVal = value.(int)
		return strconv.Itoa(intVal), nil
	case float64:
		var floatVal = value.(float64)
		return fmt.Sprintf("%g", floatVal), nil
	default:
		return "", errors.New("valueToString: invalid value type")
	}
}
