package snapshot_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot"
	"github.com/alextanhongpin/snapshot/pg"
)

type mockDB struct {
	pg.DBTX
}

func (m *mockDB) Exec(query string, args ...any) (sql.Result, error) {
	return nil, nil
}

type snapWrapper struct {
	*snapshot.Runner
}

func (w *snapWrapper) Snap(v any) {
	w.Runner.Snap(v)
}

func TestPG(t *testing.T) {
	snap := snapshot.New(t, snapshot.WithKind("yaml"))
	recorder := pg.NewSQLRecorder(new(mockDB), &snapWrapper{snap})
	_, err := recorder.Exec("select 1 + 1")
	if err != nil {
		t.Fatal(err)
	}
	_, err = recorder.Exec(`
	SELECT
		1 + 1`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = recorder.Exec("select age, name, married from users where id = $1", 1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = recorder.Exec("select name, age, married from users u where id = $1", 1)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)
	_, err = recorder.Exec("select name, age, married from users u where id = $1 and created_at > $2", 1, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = recorder.Exec("select age, name, married from users u where created_at > $1 and id = $2", now, 1)
	if err != nil {
		t.Fatal(err)
	}

	_, err = recorder.Exec("select age as a, name as n, married as m from users u where created_at > $1 and id = $2", now, 1)
	if err != nil {
		t.Fatal(err)
	}
}
