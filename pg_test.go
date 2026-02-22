package snapshot_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot"
	"github.com/alextanhongpin/snapshot/pg"
)

type mockDB struct {
	snapshot.DBTX
}

func (m *mockDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return nil, nil
}

type snapWrapper struct {
	*snapshot.S
}

func (w *snapWrapper) Snap(v any) {
	w.S.Snap(v)
}

func TestPG(t *testing.T) {

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	queries := []struct {
		stmt string
		args []any
	}{
		{"select age, name, married from users where id = $1", []any{1}},
		{"select name, age, married from users u where id = $1", []any{1}},
		{"select name, age, married from users u where id = $1 and created_at > $2", []any{1, now}},
		{"select age, name, married from users u where created_at > $1 and id = $2", []any{now, 1}},
		{"select age as a, name as n, married as m from users u where created_at > $1 and id = $2", []any{now, 1}},
	}

	snap := snapshot.New(t, snapshot.YAML)
	db := snap.DB(new(mockDB), pg.Transform)
	for _, q := range queries {
		_, err := db.ExecContext(t.Context(), q.stmt, q.args...)
		if err != nil {
			t.Fatal(err)
		}
	}
}
