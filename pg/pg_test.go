package pg_test

import (
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot/pg"
)

func TestPG(t *testing.T) {
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	queries := []struct {
		stmt string
		args []any
	}{
		{"select age, name, married from users where id = $1", []any{1}},
		{"select name, age, married from users u where id = $1", []any{1}},
		{"select married as m, age as a, name as n from users u where id = $1", []any{1}},
	}

	cached := make(map[string]*pg.SQL)
	for _, q := range queries {
		s, err := pg.NewSQL("exec_context", q.stmt, q.args...)
		if err != nil {
			t.Fatal(err)
		}
		cached[q.stmt] = s
	}

	for _, q := range queries {
		for _, o := range queries {
			if !cached[q.stmt].Equal(cached[o.stmt]) {
				t.Fatalf("not equal: %q and %q", q.stmt, o.stmt)
			}
		}
	}

	queries = []struct {
		stmt string
		args []any
	}{
		{"select name, age, married from users u where id = $1 and created_at > $2", []any{1, now}},
		{"select age, name, married from users u where created_at > $1 and id = $2", []any{now, 1}},
		{"select age as a, name as n, married as m from users u where created_at > $1 and id = $2", []any{now, 1}},
	}

	clear(cached)
	for _, q := range queries {
		s, err := pg.NewSQL("exec_context", q.stmt, q.args...)
		if err != nil {
			t.Fatal(err)
		}
		cached[q.stmt] = s
	}

	for _, q := range queries {
		for _, o := range queries {
			if !cached[q.stmt].Equal(cached[o.stmt]) {
				t.Fatalf("not equal: %q and %q", q.stmt, o.stmt)
			}
		}
	}
}
