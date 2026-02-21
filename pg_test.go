package snapshot_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot"
	"github.com/alextanhongpin/snapshot/pg"
)

type mockDB struct {
	snapshot.DBTX
}

func (m *mockDB) Exec(query string, args ...any) (sql.Result, error) {
	return nil, nil
}

type snapWrapper struct {
	*snapshot.S
}

func (w *snapWrapper) Snap(v any) {
	w.S.Snap(v)
}

func TestPG(t *testing.T) {
	opts := []snapshot.Options{
		snapshot.WithKind("yaml"),
	}
	snap := snapshot.New(t, opts...)
	db := snap.DB(new(mockDB), pg.Transform)
	_, err := db.Exec("select 1 + 1")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
	SELECT
		1 + 1`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("select age, name, married from users where id = $1", 1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec("select name, age, married from users u where id = $1", 1)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	_, err = db.Exec("select name, age, married from users u where id = $1 and created_at > $2", 1, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("select age, name, married from users u where created_at > $1 and id = $2", now, 1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec("select age as a, name as n, married as m from users u where created_at > $1 and id = $2", now, 1)
	if err != nil {
		t.Fatal(err)
	}
}
