package snapshot

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"golang.org/x/tools/txtar"
)

var (
	ErrOutOfOrder = errors.New("snapshot: out of order")
	ErrNotFound   = errors.New("snapshot: not found")
)

type filter interface {
	Filter([]byte) []byte
}

type comparer interface {
	Compare(want, got any) error
}

type formatter interface {
	Format(v any) ([]byte, string, error)
}

type parser interface {
	Parse(kind string, b []byte) (any, error)
}

type transformer interface {
	Transform(v any) error
}

type Runner struct {
	options  *options
	dest     string
	received *txtar.Archive
	snapshot *txtar.Archive
	t        *testing.T
	masked   map[string]bool
}

func New(t *testing.T, opts ...Options) *Runner {
	t.Helper()

	masked := make(map[string]bool)
	r := &Runner{
		options: NewOptions().apply(append(opts, WithMasked(masked))...),
		dest:    filepath.Join("testdata", t.Name()+".snap"),
		t:       t,
		masked:  masked,
	}
	err := r.init()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Err(); err != nil {
			t.Fatal(err)
		}
		if err := r.Save(); err != nil {
			t.Fatal(err)
		}
	})
	return r
}

func (r *Runner) Err() error {
	var res []string
	for k, v := range r.masked {
		if v {
			continue
		}
		res = append(res, k)
	}
	if len(res) == 0 {
		return nil
	}
	sort.Strings(res)
	return fmt.Errorf("%w: %s", ErrNotFound, strings.Join(res, ", "))
}

func (r *Runner) Snap(v any, opts ...Options) {
	t := r.t
	t.Helper()

	opt := r.options.Clone().apply(opts...)
	err := r.snap(v, opt.build())
	if err != nil {
		t.Fatal(err)
	}
}

func (r *Runner) snap(v any, opts *options) error {
	name := cmp.Or(opts.name, getTypeName(v))
	comparer := opts.comparer
	filter := opts.filter
	formatter := opts.formatter
	parse := opts.parser
	mask := opts.masker

	if err := mask.Transform(v); err != nil {
		return err
	}

	b, kind, err := formatter.Format(v)
	if err != nil {
		return err
	}

	curr := txtar.File{
		Name: name + "." + kind,
		Data: bytes.TrimSpace(filter.Filter(b)),
	}

	if opts.writer != nil {
		_, err := opts.writer.Write(append(curr.Data, '\n'))
		if err != nil {
			return err
		}
	}

	i := len(r.received.Files)
	r.received.Files = append(r.received.Files, curr)
	if len(r.snapshot.Files) < len(r.received.Files) {
		return nil
	}

	prev := r.snapshot.Files[i]
	if prev.Name != curr.Name {
		return fmt.Errorf("%w: want %q, got %q", ErrOutOfOrder, prev.Name, curr.Name)
	}

	want, wantErr := parse.Parse(kind, prev.Data)
	got, gotErr := parse.Parse(kind, curr.Data)
	if err := cmp.Or(wantErr, gotErr); err != nil {
		return err
	}

	return comparer.Compare(want, got)
}

func (r *Runner) Save() error {
	if r.options.artifact {
		dest := r.t.ArtifactDir() + r.t.Name() + ".snap"
		err := cmp.Or(
			// Create directory.
			os.MkdirAll(filepath.Dir(dest), 0700),

			// Write file.
			os.WriteFile(dest, txtar.Format(r.snapshot), 0644),
		)
		if err != nil {
			return err
		}
	}

	snap, recv := len(r.snapshot.Files), len(r.received.Files)
	ok := r.options.update || snap < recv
	if !ok {
		return nil
	}

	for range recv - snap {
		r.snapshot.Files = append(r.snapshot.Files, r.received.Files[snap])
		snap++
	}

	r.options.update = false

	return cmp.Or(
		// Create directory.
		os.MkdirAll(filepath.Dir(r.dest), 0700),

		// Write file.
		os.WriteFile(r.dest, txtar.Format(r.snapshot), 0644),
	)
}

func (r *Runner) Path() string {
	return r.dest
}

func newTxtar(comment []byte) *txtar.Archive {
	a := new(txtar.Archive)
	a.Comment = comment
	return a
}

func (r *Runner) init() error {
	a, err := txtar.ParseFile(r.dest)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	comment := fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	if a == nil || r.options.update {
		a = newTxtar(comment)
	}

	r.snapshot = a
	r.received = newTxtar(comment)

	return nil
}

func getTypeName(v any) string {
	if v == nil {
		// Otherwise it will return "<nil>".
		return "nil"
	}

	parts := strings.Split(fmt.Sprintf("%T", v), ".")
	part := parts[len(parts)-1]
	return part
}
