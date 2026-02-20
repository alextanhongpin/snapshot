package pg

import (
	"encoding/json"
	"fmt"

	pg_query "github.com/pganalyze/pg_query_go/v6"
)

type SQL struct {
	Args  any
	Hash  string
	Query string
}

func (s *SQL) Equal(other *SQL) bool {
	return s.Hash == other.Hash
}

func NewSQL(query string, args ...any) (*SQL, error) {
	q, err := normalize(query)
	if err != nil {
		return nil, err
	}

	h, err := pg_query.Fingerprint(query)
	if err != nil {
		return nil, err
	}

	m, err := toMap(args)
	if err != nil {
		return nil, err
	}

	return &SQL{
		Query: q,
		Hash:  h,
		Args:  m,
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

// toMap converts the slice args into a map for better diff.
// Each key is named `$n`, where `n` indicates the index of the arg in the
// slice.
func toMap(s []any) (any, error) {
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
