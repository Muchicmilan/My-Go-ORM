package query

import (
	"errors"
	"strings"
)

type SqlStatementType string

const (
	SELECT SqlStatementType = "SELECT"
	FROM   SqlStatementType = "FROM"
	WHERE  SqlStatementType = "WHERE"
)

type SqlStatement struct {
	selectClause []string
	fromClause   string
	whereClause  []string
}

func newSqlStatement(builder Builder) SqlStatement {
	return SqlStatement{
		selectClause: builder.selectAttr,
		fromClause:   builder.fromAttr,
		whereClause:  builder.whereAttr,
	}
}

func (s SqlStatement) TranslateToSql() (string, error) {
	if len(s.selectClause) == 0 {
		return "", errors.New("SqlStatement: no select clause found")
	}
	ret := string(SELECT) + " " + strings.Join(s.selectClause, ", ") + "\n"
	if len(s.fromClause) == 0 {
		return "", errors.New("SqlStatement: no from clause found")
	}
	ret += string(FROM) + " " + s.fromClause + "\n"
	if len(s.whereClause) > 0 {
		ret += string(WHERE) + " " + strings.Join(s.whereClause, "") + "\n"
	}
	return ret, nil
}
