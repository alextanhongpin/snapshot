# mysql

MySQL query recorder for `github.com/alextanhongpin/snapshot`.

The recorder implements the `snapshot` DB recorder interface and returns a
`SQL` struct for each database call. Query equality is determined by
`vitess.io/vitess/go/vt/sqlparser.QueryMatchesTemplates`, so semantically
equivalent queries are considered equal.

## Usage

```go
import (
    "github.com/alextanhongpin/snapshot"
    "github.com/alextanhongpin/snapshot/mysql"
)

func TestDB(t *testing.T) {
    s := snapshot.New(t, snapshot.IgnoreFields(mysql.SQL{}, "Args"))
    db := s.DB(myDB, mysql.New())

    db.ExecContext(ctx, "SELECT * FROM users WHERE id = ?", id)
}
```

## API

```go
func New() *MySQL
func (m *MySQL) Record(method, query string, args ...any) (SQL, error)
```

`SQL.Equal` uses sqlparser template matching for comparison.
