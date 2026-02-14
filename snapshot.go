package snapshot

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot/internal"
	gocmp "github.com/google/go-cmp/cmp"
	"golang.org/x/tools/txtar"
)

type filter interface {
	Filter([]byte) []byte
}

type Runner struct {
	update       bool
	filter       filter
	ignoreFields []string
	maskFields   []string
	// Update
	out string
	t   *testing.T
	a   *txtar.Archive
	b   int
	i   int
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
	f := &Runner{
		out:    path,
		t:      t,
		a:      a,
		b:      b,
		filter: internal.NewMultiFilter(nil),
	}
	for _, o := range opts {
		o(f)
	}
	if f.update {
		a = new(txtar.Archive)
		a.Comment = fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	}
	t.Cleanup(func() {
		if err := f.save(); err != nil {
			t.Fatal(err)
		}
	})
	return f
}

func (f *Runner) Snap(v any, opts ...any) {
	t := f.t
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
	prev, ok := f.next()
	if !ok {
		f.a.Files = append(f.a.Files, curr)
		return
	}

	// Mismatch.
	if prev.Name != curr.Name {
		t.Fatalf("SequenceMismatchError: want %s, got %s. Update your snapshot.", prev.Name, curr.Name)
	}

	{
		curr.Data = bytes.TrimSpace(f.filter.Filter(curr.Data))
		prev.Data = bytes.TrimSpace(f.filter.Filter(prev.Data))

		// Post processing filters...
		a, erra := asAny(prev.Data)
		b, errb := asAny(curr.Data)
		if err := cmp.Or(erra, errb); err != nil {
			t.Fatal(err)
		}

		a = internal.Prune(a, f.ignoreFields...)
		b = internal.Mask(b, "[REDACTED]", f.maskFields...)
		b = internal.Prune(b, f.ignoreFields...)
		// Conflict.
		if diff := gocmp.Diff(b, a); diff != "" {
			t.Fatalf("-want/+got:\n%s", diff)
		}
	}
}

func (f *Runner) next() (txtar.File, bool) {
	if f.b > f.i {
		defer func() {
			f.i++
		}()
		return f.a.Files[f.i], true
	}

	return txtar.File{}, false
}

func (f *Runner) save() error {
	if !f.update && f.b == len(f.a.Files) {
		return nil
	}

	// Preprocessing filters...
	for i, d := range f.a.Files {
		d.Data = f.filter.Filter(d.Data)
		a, err := asAny(d.Data)
		if err != nil {
			return err
		}
		a = internal.Mask(a, "[REDACTED]", f.maskFields...)
		b, err := json.MarshalIndent(a, "", " ")
		if err != nil {
			return err
		}
		d.Data = b
		f.a.Files[i] = d
	}

	return cmp.Or(
		os.MkdirAll(filepath.Dir(f.out), 0700),
		os.WriteFile(f.out, txtar.Format(f.a), 0644),
	)
}

func asAny(b []byte) (any, error) {
	if !json.Valid(b) {
		return string(b), nil
	}
	var a any
	err := json.Unmarshal(b, &a)
	return a, err
}
