package postgres

import (
	pg_query "github.com/pganalyze/pg_query_go/v6"
)

type SQL struct {
	Method string `json:"method"`
	Query  string `json:"query"`
	Args   []any  `json:"args"`
}

func (s SQL) Equal(o SQL) bool {
	a, err := pg_query.Fingerprint(s.Query)
	if err != nil {
		return false
	}
	b, err := pg_query.Fingerprint(o.Query)
	if err != nil {
		return false
	}
	return a == b
}

type recorder interface {
	Record(method, query string, args ...any) (SQL, error)
}

var _ recorder = (*Postgres)(nil)

type Postgres struct {
}

func New() *Postgres {
	return new(Postgres)
}

func (p *Postgres) Record(method, query string, args ...any) (SQL, error) {
	return SQL{
		Args:   args,
		Method: method,
		Query:  query,
	}, nil
}
