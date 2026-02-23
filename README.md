# snapshot

`snapshot` is a lightweight snapshot testing library for Go.  It records the
output of a test, writes it to a `.snap` file, and on subsequent runs compares
the new output with the existing snapshot.  It supports a wide range of data
types, custom serializers, database queries, HTTP handlers, and HTTP round
trippers.

Unlike many snapshot libraries, `snapshot` stores snapshots as a single
txtar‑formatted file, allowing snapshots for a single test to live in the same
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
    // `snapshot.New` creates a snapshot helper that automatically
    // registers a cleanup to save the snapshot after the test finishes.
    s := snapshot.New(t)

    // Snapshot any Go value.
    s.Snap(struct{ Name string }{"Alice"})

    // Use a custom output location.
    s.Snap("hello", snapshot.OutputFile("custom.snap"))
}
```

Running the test for the first time creates `TestSomething.snap` in the same
directory as the test file.  Re‑run the test to verify that the output
matches the snapshot.  To update snapshots, run with the `-update` flag:

```bash
go test -update ./...
```

## Core concepts

| Feature | What it does | Typical usage |
|---------|--------------|---------------|
| **Snap** | Record an arbitrary value | `s.Snap(value)` |
| **DB** | Record the result of a DB query, optionally transformed | `s.DB(db, transform)` |
| **HTTP** | Wrap an `http.Handler` or `http.HandlerFunc` and snapshot request/response | `s.HTTPFunc(handler)` |
| **RoundTrip** | Wrap an `http.RoundTripper` to snapshot client traffic | `s.RoundTrip(rt)` |
| **Options** | Configure formatting, filtering, masking, ignoring, etc. | `snapshot.Kind("json"), snapshot.Mask("password")` |

### Options

All helpers accept optional `snapshot.Options`.  Common options are
exported as constants for convenience.

```go
snapshot.Kind("yaml"),
snapshot.Mask("password"),
snapshot.Ignore("createdAt"),
snapshot.Filter(`(The password is)\s+(\w+)`, "$1 [REDACTED]"),
snapshot.OutputDir("./snapshots"),
```

#### Formatters & Parsers

You can supply a custom formatter and parser to support non‑standard
serialization formats.  See `TestSnapshot_WithCustom` for an example.

#### Registries

The registry lets you attach default options per concrete type.  Useful when
you have a set of domain structs that always need masking or a custom
format.

## Usage patterns

### Simple snapshot
```go
s := snapshot.New(t)
 s.Snap("hello world")
```

### Masking fields
```go
s := snapshot.New(t, snapshot.Mask("password"))
 s.Snap(struct{ Password string }{"secret"}) // → "****"
```

### Ignoring volatile data
```go
s := snapshot.New(t, snapshot.Ignore("createdAt"))
 s.Snap(map[string]any{"createdAt": time.Now()}) // timestamp removed
```

### Custom formatter
```go
type custom struct{}
func (c *custom) kind() string { return "custom" }
func (c *custom) Parse(b []byte, kind string) (any, error) { return string(bytes.TrimSpace(b)), nil }
func (c *custom) Format(v any, kind string) ([]byte, error) { return []byte("custom"), nil }

s := snapshot.New(t, snapshot.Formatter(&custom{}), snapshot.Kind("custom"))
s.Snap("foo")
```

### Database snapshots
```go
// Assume db implements `DBTX` (a subset of *sql.DB).
transform := func(method, query string, args ...any) (any, error) {
    // Convert the result to a Go value.
    return []string{"row1", "row2"}, nil
}

s := snapshot.New(t)
 dbSnap := s.DB(db, transform)
 // Use `dbSnap` like a normal DB handle.
```

### HTTP handler snapshots
```go
handler := func(w http.ResponseWriter, r *http.Request) {
    // ...
}
wrapped := s.HTTPFunc(handler)
// Use `wrapped` in tests.
```

### Round‑trip snapshots
```go
client := &http.Client{Transport: s.RoundTrip(http.DefaultTransport)}
// Make requests with `client`; each request/response will be snapshot.
```

## Running tests with updates

Snapshots are compared on every test run.  To update them, pass the
`-update` flag:

```bash
go test -update ./...
```

The flag is consumed by the examples in the test suite (see
`TestMain` in `snapshot_test.go`).

## License

MIT.  See [LICENSE](LICENSE) for details.

