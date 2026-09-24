# snapshot

`snapshot` is a lightweight snapshot testing library for Go. It records the
output of a test, writes it to a `.snap` file, and on subsequent runs compares
the new output with the existing snapshot. It supports JSON, YAML, text and
struct snapshots, database queries, HTTP handlers and HTTP round trippers.

Unlike many snapshot libraries, `snapshot` stores snapshots as a single
txtar-formatted file, allowing snapshots for a single test to live in the same
directory as the test file.

## Installation

```bash
go get github.com/alextanhongpin/snapshot
```

The package has no external dependencies beyond the Go standard library.

## Quick start

```go
import "github.com/alextanhongpin/snapshot"

func TestSomething(t *testing.T) {
    // snapshot.New creates a helper that automatically saves the snapshot
    // after the test finishes.
    s := snapshot.New(t)

    // Snapshot values as JSON, YAML, text or struct.
    s.JSON(struct{ Name string }{"Alice"})
    s.YAML(struct{ Name string }{"Alice"})
    s.Struct(struct{ Name string }{"Alice"})
    s.Text("hello world")

    // Package-level helpers are also available
    snapshot.JSON(t, "hello")
    snapshot.Struct(t, struct{ Name string }{"Bob"})
}
```

Running the test for the first time creates `TestSomething.snap` in the same
directory as the test file. Re-run the test to verify output matches.
To update snapshots, run with the `-update` flag:

```bash
go test -update ./...
```

The flag is consumed by the test suite via `snapshot.Update`.

## Core concepts

| Feature | What it does | Typical usage |
|---------|--------------|---------------|
| **JSON/YAML/Struct/Text** | Record a value with a codec | `s.JSON(v)`, `s.YAML(v)`, `s.Struct(v)`, `s.Text(v)` |
| **Schema** | Record JSON/YAML schema for a type | `s.JSONSchema(v)`, `s.YAMLSchema(v)` |
| **DB** | Wrap a DBTX and snapshot queries | `s.DB(db, recorder)` |
| **HTTP** | Wrap an `http.Handler` and snapshot request/response | `s.HTTP(handler)` |
| **RoundTrip** | Wrap an `http.RoundTripper` to snapshot traffic | `s.RoundTrip(rt)` |
| **Options** | Configure comparison, filtering, ignoring | `snapshot.IgnoreFields(T{}, "field")` |

### Options

Helpers accept `snapshot.Option`. Common options:

```go
snapshot.IgnoreFields(User{}, "CreatedAt")
snapshot.IgnoreTypes(uuid.UUID{})
snapshot.IgnoreMapEntries("id", "created")
snapshot.IgnoreInterfaces(io.Reader{})
snapshot.Filter(`(password is)\s+(\w+)`, "$1 [REDACTED]")
snapshot.Update // enable automatic update mode
snapshot.CmpOpts(cmpopts...)
```

Global defaults can be set with `snapshot.SetOptions(...)`.

#### Custom codecs

You can supply a custom codec for non-standard serialization.

```go
type custom struct{}

func (c *custom) Kind() string { return "custom" }
func (c *custom) Decode(b []byte) (any, error) {
    return string(bytes.TrimSpace(b)), nil
}
func (c *custom) Encode(v any) ([]byte, error) {
    return []byte("custom"), nil
}

s := snapshot.New(t)
s.Codec("foo", "bar", &custom{})
```

## Usage patterns

### Simple snapshot

```go
s := snapshot.New(t)
s.JSON("hello world")
```

### Ignoring volatile data

```go
type User struct {
    Name      string
    CreatedAt time.Time
}

s := snapshot.New(t, snapshot.IgnoreFields(User{}, "CreatedAt"))
s.JSON(&User{Name: "john", CreatedAt: time.Now()})
```

### Filtering sensitive data

```go
s := snapshot.New(t, snapshot.Filter(`(password is)\s+(\w+)`, "$1 [REDACTED]"))
s.JSON("The password is secret")
```

### Database snapshots

`snapshot.DB` wraps a `DBTX` and records each call via a recorder. The
`postgres` and `mysql` packages provide ready-made recorders.

```go
import "github.com/alextanhongpin/snapshot/postgres"

s := snapshot.New(t, snapshot.IgnoreFields(postgres.SQL{}, "Args"))
db := s.DB(myDB, postgres.New())
db.ExecContext(ctx, "SELECT * FROM users WHERE id = $1", id)
```

The recorder returns a `SQL` struct containing method, query and args.
Equality is based on query fingerprinting, so semantically equivalent SQL is
considered equal without normalizing the query string.

### HTTP handler snapshots

```go
handler := func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"ok":true}`))
}

s := snapshot.New(t)
wrapped := s.HTTP(http.HandlerFunc(handler))
// use wrapped in tests
```

Request and response bodies are snapshot automatically. Use
`snapshot.IgnoreFields(snapshot.Request{}, "Body")` to ignore dynamic content.

### Round-trip snapshots

```go
client := &http.Client{Transport: s.RoundTrip(http.DefaultTransport)}
// every request/response made via client is snapshot
```

## Running tests with updates

Snapshots are compared on every test run. To update them, pass `-update`:

```bash
go test -update ./...
```

Or enable programmatically:

```go
s := snapshot.New(t, snapshot.Update)
```

## License

MIT. See [LICENSE](LICENSE) for details.
