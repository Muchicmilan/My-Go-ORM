package condition

type Operation string

const (
	EQUALS                 Operation = "="
	NOT_EQUALS             Operation = "!="
	GREATER_THAN           Operation = ">"
	LESSER_THAN            Operation = "<"
	GREATER_THAN_OR_EQUALS Operation = ">="
	LESSER_THAN_OR_EQUALS  Operation = "<="
	LIKE                   Operation = "LIKE"
)

type MultiConditionOperation string

const (
	WHERE_START MultiConditionOperation = "WHERE"
	AND         MultiConditionOperation = "AND"
	OR          MultiConditionOperation = "OR"
)
