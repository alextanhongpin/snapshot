package postgres_test

import (
	"context"
	"database/sql"
	"testing"
	"time"
	"uuid"

	"github.com/alextanhongpin/snapshot"
	"github.com/alextanhongpin/snapshot/postgres"
)

func TestPostgres(t *testing.T) {
	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	queries := []struct {
		stmt string
		args []any
	}{
		{"select age, name, married from users where id = $1", []any{1}},
		{"select name, age, married from users u where id = $1", []any{1}},
		{"select married as m, age as a, name as n from users u where id = $1", []any{1}},
	}

	cached := make(map[string]postgres.SQL)
	pg := postgres.New()
	for _, q := range queries {
		s, err := pg.Record("exec_context", q.stmt, q.args...)
		if err != nil {
			t.Fatal(err)
		}
		cached[q.stmt] = s
	}

	for _, q := range cached {
		for _, o := range cached {
			if q.Fingerprint != o.Fingerprint {
				t.Fatalf("not equal: %q and %q", q.Query, o.Query)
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
		s, err := postgres.New().Record("exec_context", q.stmt, q.args...)
		if err != nil {
			t.Fatal(err)
		}
		cached[q.stmt] = s
	}

	for _, q := range cached {
		for _, o := range cached {
			if q.Fingerprint != o.Fingerprint {
				t.Fatalf("not equal: %q and %q", q.Query, o.Query)
			}
		}
	}
}

func TestSnapshot(t *testing.T) {
	snap := snapshot.New(t, snapshot.IgnoreFields(postgres.SQL{}, "Args"))
	db := snap.DB(&mockDB{}, postgres.New())
	_, err := db.ExecContext(t.Context(), "select * from users where id = $1", uuid.NewV7())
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
