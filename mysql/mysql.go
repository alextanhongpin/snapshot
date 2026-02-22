package mysql

import (
	"encoding/json"
	"fmt"

	"vitess.io/vitess/go/vt/sqlparser"
)

type SQL struct {
	Args   any    `json:"args"`
	Method string `json:"method"`
	Query  string `json:"query"`
}

func (s *SQL) Equal(other *SQL) bool {
	parser := sqlparser.NewTestParser()
	// To ignore variables, we can redact the statement.
	// parser.RedactSQLQuery(a)
	ok, err := parser.QueryMatchesTemplates(s.Query, []string{other.Query})
	if err != nil {
		panic(err)
	}

	return ok
}

func Transform(method, query string, args ...any) (any, error) {
	return NewSQL(method, query, args...)
}

func NewSQL(method, query string, args ...any) (*SQL, error) {
	m, err := mapArgs(args)
	if err != nil {
		return nil, err
	}

	return &SQL{
		Args:   m,
		Method: method,
		Query:  query,
	}, nil
}

// toMap converts the slice args into a map for better diff.
// Each key is named `:vn`, where `n` indicates the index of the arg in the
// slice.
func mapArgs(s []any) (any, error) {
	m := make(map[string]any)
	for k, v := range s {
		m[fmt.Sprintf(":v%d", k+1)] = v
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
