package mysql_test

import (
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot/mysql"
)

func TestMySQL(t *testing.T) {
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	queries := []struct {
		stmt string
		args []any
	}{
		{"select age, name, married from users where id = ?", []any{1}},
		{"select name, age, married from users u where id = ?", []any{1}},
		{"select married as m, age as a, name as n from users u where id = ?", []any{1}},
	}

	cached := make(map[string]*mysql.SQL)
	for _, q := range queries {
		s, err := mysql.NewSQL("exec_context", q.stmt, q.args...)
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
		{"select name, age, married from users u where id = ? and created_at > ?", []any{1, now}},
		{"select age, name, married from users u where created_at > ? and id = ?", []any{now, 1}},
		{"select age as a, name as n, married as m from users u where created_at > ? and id = ?", []any{now, 1}},
	}

	clear(cached)
	for _, q := range queries {
		s, err := mysql.NewSQL("exec_context", q.stmt, q.args...)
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
