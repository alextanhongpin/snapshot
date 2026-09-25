package postgres

import (
	pg_query "github.com/pganalyze/pg_query_go/v6"
)

type SQL struct {
	Method      string `json:"method"`
	Query       string `json:"query"`
	Args        []any  `json:"args"`
	Fingerprint string `json:"fingerprint"`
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
	f, err := pg_query.Fingerprint(query)
	if err != nil {
		return SQL{}, err
	}
	q, err := Normalize(query)
	if err != nil {
		return SQL{}, err
	}
	return SQL{
		Args:        args,
		Method:      method,
		Query:       q,
		Fingerprint: f,
	}, nil
}

// Normalize standardize the capitalization and strip of new lines etc.
func Normalize(q string) (string, error) {
	stmt, err := pg_query.Parse(q)
	if err != nil {
		return "", err
	}

	q, err = pg_query.Deparse(stmt)
	if err != nil {
		return "", err
	}

	return q, nil
}
