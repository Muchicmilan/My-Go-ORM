package clauses

type Clause string

const (
	SELECT Clause = "SELECT"
	FROM   Clause = "FROM"
	WHERE  Clause = "WHERE"
)
