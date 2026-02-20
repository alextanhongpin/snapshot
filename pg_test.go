package snapshot_test

import (
	"database/sql"
	"testing"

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
	snap := snapshot.New(t)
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
}
