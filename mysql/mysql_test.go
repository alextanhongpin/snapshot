package mysql_test

import (
	"context"
	"database/sql"
	"testing"
	"time"
	"uuid"

	"github.com/alextanhongpin/snapshot"
	"github.com/alextanhongpin/snapshot/mysql"
)

func TestMySQL(t *testing.T) {
	t.Skip("new version doesn't match")
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	queries := []struct {
		stmt string
		args []any
	}{
		{"select age, name, married from users where id = ?", []any{1}},
		{"select name, age, married from users u where id = ?", []any{1}},
		{"select married as m, age as a, name as n from users u where id = ?", []any{1}},
	}

	cached := make(map[string]mysql.SQL)
	db := mysql.New()
	for _, q := range queries {
		s, err := db.Record("exec_context", q.stmt, q.args...)
		if err != nil {
			t.Fatal(err)
		}
		cached[q.stmt] = s
	}

	for _, q := range cached {
		for _, o := range cached {
			if q.Query != o.Query {
				t.Fatalf("not equal: %q and %q", q.Query, o.Query)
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
		s, err := db.Record("exec_context", q.stmt, q.args...)
		if err != nil {
			t.Fatal(err)
		}
		cached[q.stmt] = s
	}

	for _, q := range cached {
		for _, o := range cached {
			if q.Query != o.Query {
				t.Fatalf("not equal: %q and %q", q.Query, o.Query)
			}
		}
	}

}

func TestSnapshot(t *testing.T) {
	snap := snapshot.New(t, snapshot.IgnoreFields(mysql.SQL{}, "Args"))
	db := snap.DB(&mockDB{}, mysql.New())
	_, err := db.ExecContext(t.Context(), "select * from users where id = ?", uuid.NewV7())
	if err != nil {
		t.Fatal(err)
	}
}

type mockDB struct {
	sql.DB
}

type mockResult struct {
	sql.Result
}

func (m *mockDB) ExecContext(ctx context.Context, stmt string, args ...any) (sql.Result, error) {
	return &mockResult{}, nil
}
