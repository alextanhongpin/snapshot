package snapshot

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alextanhongpin/snapshot/internal"
	"golang.org/x/tools/txtar"
)

var (
	ErrDiff       = errors.New("diff")
	ErrOutOfOrder = errors.New("out of order")
)

type filter interface {
	Filter([]byte) []byte
}

type comparer interface {
	Compare(want, got any) error
}

type formatter interface {
	Format(v any) ([]byte, error)
	Kind() string
	Parse([]byte, any) error
}

type Runner struct {
	archive   *txtar.Archive
	comparer  comparer
	dest      string
	filter    filter
	formatter formatter
	offset    int
	size      int
	t         *testing.T
	update    bool
}

func New(t *testing.T, opts ...Options) *Runner {
	t.Helper()

	r := &Runner{
		comparer:  internal.NewComparer(),
		dest:      filepath.Join("testdata", t.Name()+".snap"),
		filter:    internal.NewFilter(nil),
		formatter: internal.NewJsonFormatter(),
		t:         t,
	}
	for _, o := range opts {
		o(r)
	}
	err := r.init()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Save(); err != nil {
			t.Fatal(err)
		}
	})
	return r
}

func (r *Runner) Snap(v any) {
	t := r.t
	t.Helper()

	err := r.snap(v)
	if err != nil {
		t.Fatal(err)
	}
}

func (r *Runner) snap(v any) error {
	b, err := r.formatter.Format(v)
	if err != nil {
		return err
	}

	curr := txtar.File{
		Name: getTypeName(v) + "." + r.formatter.Kind(),
		Data: bytes.TrimSpace(r.filter.Filter(b)),
	}

	prev, ok := r.next()
	if !ok {
		r.archive.Files = append(r.archive.Files, curr)
		return nil
	}

	if prev.Name != curr.Name {
		return fmt.Errorf("%w: want %q, got %q", ErrOutOfOrder, prev.Name, curr.Name)
	}

	var want, got any
	wantErr := r.formatter.Parse(prev.Data, &want)
	gotErr := r.formatter.Parse(curr.Data, &got)
	if err := cmp.Or(wantErr, gotErr); err != nil {
		return err
	}

	err = r.comparer.Compare(want, got)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDiff, err)
	}

	return nil
}

func (r *Runner) next() (txtar.File, bool) {
	if r.size > r.offset {
		defer func() {
			r.offset++
		}()
		return r.archive.Files[r.offset], true
	}

	return txtar.File{}, false
}

func (r *Runner) Save() error {
	ok := r.update || r.size != len(r.archive.Files)
	if !ok {
		return nil
	}
	r.size = len(r.archive.Files)
	r.update = false

	return cmp.Or(
		// Create directory.
		os.MkdirAll(filepath.Dir(r.dest), 0700),

		// Write file.
		os.WriteFile(r.dest, txtar.Format(r.archive), 0644),
	)
}

func (r *Runner) Path() string {
	return r.dest
}

func (r *Runner) init() error {
	a, err := txtar.ParseFile(r.dest)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if a == nil || r.update {
		a = new(txtar.Archive)
		a.Comment = fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	}
	r.archive = a
	r.size = len(a.Files)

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
