package pg

import (
	"encoding/json"
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

type SQL struct {
	Args   any    `json:"args"`
	Method string `json:"method"`
	Query  string `json:"query"`
}

func (s *SQL) Equal(other *SQL) bool {
	l, err := pg_query.Fingerprint(s.Query)
	if err != nil {
		panic(err)
	}
	r, err := pg_query.Fingerprint(other.Query)
	if err != nil {
		panic(err)
	}

	return l == r
}

func Transform(method, query string, args ...any) (any, error) {
	return NewSQL(method, query, args...)
}

func NewSQL(method, query string, args ...any) (*SQL, error) {
	q, err := normalize(query)
	if err != nil {
		return nil, err
	}

	m, err := mapArgs(args)
	if err != nil {
		return nil, err
	}

	return &SQL{
		Args:   m,
		Method: method,
		Query:  q,
	}, nil
}

// normalize standardize the capitalization and strip of new lines etc.
func normalize(q string) (string, error) {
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

// mapArgs converts the slice args into a map for better diff.
// Each key is named `$n`, where `n` indicates the index of the arg in the
// slice.
func mapArgs(s []any) (any, error) {
	m := make(map[string]any)
	for k, v := range s {
		m[fmt.Sprintf("$%d", k+1)] = v
	}

	// Marshal/unmarshal to avoid type issues such as
	// int/float.
	// In JSON, there's only float.
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}

	var a any
	if err := json.Unmarshal(b, &a); err != nil {
		return nil, err
	}

	return a, nil
}
