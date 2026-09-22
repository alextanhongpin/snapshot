package mysql

import (
	querypb "vitess.io/vitess/go/vt/proto/query"
	"vitess.io/vitess/go/vt/sqlparser"
)

type SQL struct {
	Method string `json:"method"`
	Query  string `json:"query"`
	Args   []any  `json:"args"`
}

func (s *SQL) Equal(o *SQL) bool {
	return s.Query == o.Query
}

type recorder interface {
	Record(method, query string, args ...any) (any, error)
}

var _ recorder = (*MySQL)(nil)

type MySQL struct {
}

func New() *MySQL {
	return new(MySQL)
}

func (m *MySQL) Record(method, query string, args ...any) (any, error) {
	return m.Transform(method, query, args...)
}

func (m *MySQL) Transform(method, query string, args ...any) (*SQL, error) {
	q, err := Normalize(query)
	if err != nil {
		return nil, err
	}

	return &SQL{
		Args:   args,
		Method: method,
		Query:  q,
	}, nil
}

// Normalize standardize the capitalization and strip of new lines etc.
func Normalize(q string) (string, error) {
	parser := sqlparser.NewTestParser()
	q, err := parser.NormalizeAlphabetically(q)
	if err != nil {
		return "", err
	}
	stmt, reservedVars, err := parser.Parse2(q)
	if err != nil {
		return "", err
	}

	bv := make(map[string]*querypb.BindVariable)
	out, err := sqlparser.Normalize(stmt, sqlparser.NewReservedVars("", reservedVars), bv, true, "ks", 0, "", map[string]string{}, nil, nil)
	if err != nil {
		return "", err
	}
	normalized := sqlparser.CanonicalString(out.AST)
	return normalized, nil
}
