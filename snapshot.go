package snapshot

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	gocmp "github.com/google/go-cmp/cmp"
	"golang.org/x/tools/txtar"
)

type Runner struct {
	update  bool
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

type Options func(r *Runner)

func Redact(patterns ...string) Options {
	f := make(map[string]string)
	for _, p := range patterns {
		f[p] = `"[REDACTED]"`
	}
	return WithFilters(f)
}

func WithFilters(filters map[string]string) Options {
	return func(r *Runner) {
		r.filters = filters
	}
}

func New(t *testing.T, opts ...Options) *Runner {
	path := filepath.Join("testdata", t.Name()+".snap")
	a, err := txtar.ParseFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if a == nil {
		a = new(txtar.Archive)
		a.Comment = fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	}
	b := len(a.Files)
	r := &Runner{
		out: path,
		t:   t,
		a:   a,
		b:   b,
	}
	for _, o := range opts {
		o(r)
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
		t.Fatalf("SequenceMismatchError: want %s, got %s. Update your snapshot.", prev.Name, curr.Name)
	}

	{
		for k, v := range r.filters {
			re := regexp.MustCompile(k)
			prev.Data = re.ReplaceAll(prev.Data, []byte(v))
			curr.Data = re.ReplaceAll(curr.Data, []byte(v))
		}
		curr.Data = bytes.TrimSpace(curr.Data)
		prev.Data = bytes.TrimSpace(prev.Data)
		// Post processing filters...
		var a, b any
		var erra, errb error
		if json.Valid(prev.Data) {
			a, erra = as[any](prev.Data)
		} else {
			a = string(prev.Data)
		}
		if json.Valid(curr.Data) {
			b, errb = as[any](curr.Data)
		} else {
			b = string(curr.Data)
		}
		if err := cmp.Or(erra, errb); err != nil {
			t.Fatal("COMP", err)
		}

		// Conflict.
		if diff := gocmp.Diff(b, a); diff != "" {
			t.Fatalf("want-/got+:\n%s", diff)
		}
	}
}

func (r *Runner) next() (txtar.File, bool) {
	if r.b > r.i {
		defer func() {
			r.i++
		}()
		return r.a.Files[r.i], true
	}

	return txtar.File{}, false
}

func (r *Runner) save() error {
	if !r.update && r.b == len(r.a.Files) {
		return nil
	}

	p := make(map[string]*regexp.Regexp)
	for k, v := range r.filters {
		p[v] = regexp.MustCompile(k)
	}

	// Preprocessing filters...
	for i, d := range r.a.Files {
		for v, k := range p {
			d.Data = k.ReplaceAll(d.Data, []byte(v))
		}
		r.a.Files[i] = d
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
