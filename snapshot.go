package snapshot

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"
	"golang.org/x/tools/txtar"
)

type Runner struct {
	filters map[string]string
	// Filters ...
	// Redact ...
	// Update
	out string
	t   *testing.T
	a   *txtar.Archive
	b   int
	i   int
}

func New(t *testing.T, opts ...any) *Runner {
	path := filepath.Join("testdata", t.Name()+".snap")
	a, err := txtar.ParseFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if a == nil {
		a = new(txtar.Archive)
	}
	b := len(a.Files)
	r := &Runner{
		out: path,
		t:   t,
		a:   a,
		b:   b,
	}
	t.Cleanup(func() {
		if err := r.save(); err != nil {
			t.Fatal(err)
		}
	})
	return r
}

func (r *Runner) Snap(v any, opts ...any) {
	t := r.t
	t.Helper()

	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(fmt.Sprintf("%T", v), ".")
	part := parts[len(parts)-1]

	// Get marshaller
	curr := txtar.File{
		Name: part + ".json",
		Data: b,
	}
	prev, ok := r.next()
	if !ok {
		r.a.Files = append(r.a.Files, curr)
		return
	}

	// Mismatch.
	if prev.Name != curr.Name {
		t.Fatalf("want %s, got %s", prev.Name, curr.Name)
	}

	{
		// Post processing filters...
		a, erra := as[any](prev.Data)
		b, errb := as[any](curr.Data)
		if err := cmp.Or(erra, errb); err != nil {
			t.Fatal(err)
		}

		// Conflict.
		if diff := gocmp.Diff(b, a); diff != "" {
			t.Fatalf("want-/got+:\n%s", diff)
		}
	}
}

func (r *Runner) next() (txtar.File, bool) {
	if len(r.a.Files) > r.i {
		defer func() {
			r.i++
		}()
		return r.a.Files[r.i], true
	}

	return txtar.File{}, false
}

func (r *Runner) save() error {
	if r.b == len(r.a.Files) {
		return nil
	}

	p := make(map[string]*regexp.Regexp)
	for k, v := range r.filters {
		p[v] = regexp.MustCompile(k)
	}

	// Preprocessing filters...
	for _, d := range r.a.Files {
		for v, k := range p {
			d.Data = k.ReplaceAll(d.Data, []byte(v))
		}
	}

	return cmp.Or(
		os.MkdirAll(filepath.Dir(r.out), 0700),
		os.WriteFile(r.out, txtar.Format(r.a), 0644),
	)
}

func as[T any](b []byte) (T, error) {
	var t T
	err := json.Unmarshal(b, &t)
	return t, err
}
