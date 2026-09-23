package mysql

import (
	"vitess.io/vitess/go/vt/sqlparser"
)

type SQL struct {
	Method string `json:"method"`
	Query  string `json:"query"`
	Args   []any  `json:"args"`
}

func (s SQL) Equal(o SQL) bool {
	parser := sqlparser.NewTestParser()
	match, _ := parser.QueryMatchesTemplates(o.Query, []string{s.Query})
	return match
}

type recorder interface {
	Record(method, query string, args ...any) (SQL, error)
}

var _ recorder = (*MySQL)(nil)

type MySQL struct {
}

func New() *MySQL {
	return new(MySQL)
}

func (m *MySQL) Record(method, query string, args ...any) (SQL, error) {
	return SQL{
		Args:   args,
		Method: method,
		Query:  query,
	}, nil
}
