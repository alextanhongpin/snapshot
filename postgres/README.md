# postgres

PostgreSQL query recorder for `github.com/alextanhongpin/snapshot`.

The recorder implements the `snapshot` DB recorder interface and returns a
`SQL` struct for each database call. The struct contains the method name,
query string and arguments. Query equality is determined by PostgreSQL
fingerprinting via `pg_query.Fingerprint`, so semantically equivalent queries
are considered equal regardless of formatting.

## Usage

```go
import (
    "github.com/alextanhongpin/snapshot"
    "github.com/alextanhongpin/snapshot/postgres"
)

func TestDB(t *testing.T) {
    s := snapshot.New(t, snapshot.IgnoreFields(postgres.SQL{}, "Args"))
    db := s.DB(myDB, postgres.New())

    db.ExecContext(ctx, "SELECT * FROM users WHERE id = $1", id)
}
```

The `SQL` struct is snapshot as YAML by default:

```yaml
method: exec_context
query: select * from users where id = $1
args:
- 01...
```

## API

```go
func New() *Postgres
func (p *Postgres) Record(method, query string, args ...any) (SQL, error)
```

`SQL.Equal` uses `pg_query.Fingerprint` for comparison. The query string is
not normalized; normalization was removed in favor of fingerprint-based
equality.

## Notes

- `postgres.New()` returns a lightweight recorder with no state.
- Combine with `snapshot.IgnoreFields(postgres.SQL{}, "Args")` to ignore
  volatile arguments while still verifying query shapes.
