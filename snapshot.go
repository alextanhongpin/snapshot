package snapshot

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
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
	Format(v any) ([]byte, string, error)
}

type parser interface {
	Parse([]byte) (any, error)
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
}

func New(t *testing.T, opts ...Options) *Runner {
	t.Helper()

	r := &Runner{
		options: NewOptions().apply(opts...),
		dest:    filepath.Join("testdata", t.Name()+".snap"),
		t:       t,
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

func (r *Runner) Snap(v any, opts ...Options) {
	t := r.t
	t.Helper()

	opt := r.options.Clone().apply(opts...).build()
	err := r.snap(v, opt)
	if err != nil {
		t.Fatal(err)
	}
}

func (runner *Runner) HTTP(next http.Handler, opts ...Options) http.Handler {
	opt := runner.options.Clone().apply(opts...)
	fn := func(w http.ResponseWriter, r *http.Request) error {
		rb, err := internal.ReadRequestBody(r)
		if err != nil {
			return err
		}

		next.ServeHTTP(w, r)
		r.Body = io.NopCloser(bytes.NewReader(rb))

		rr, ok := w.(*httptest.ResponseRecorder)
		if !ok {
			return errors.New("not *httptest.ResponseRecorder")
		}
		resp := rr.Result()
		resp.Request = r

		_, err = internal.ReadResponseBody(resp)
		if err != nil {
			return err
		}

		o := opt.build()
		masker := o.masker.(*internal.Masker)
		ro := o.Clone().apply(WithName("request"))
		wo := o.Clone().apply(WithName("response"))
		return cmp.Or(
			runner.snap(internal.NewRequest(r), ro),
			runner.snap(internal.NewResponse(resp), wo),
			masker.Err(),
		)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := runner.t
		if err := fn(w, r); err != nil {
			t.Fatal(err)
		}
	})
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

	i := len(r.received.Files)
	r.received.Files = append(r.received.Files, curr)
	if len(r.snapshot.Files) < len(r.received.Files) {
		return nil
	}

	prev := r.snapshot.Files[i]
	if prev.Name != curr.Name {
		return fmt.Errorf("%w: want %q, got %q", ErrOutOfOrder, prev.Name, curr.Name)
	}

	var want, got any
	var wantErr, gotErr error
	if p, ok := v.(parser); ok {
		want, wantErr = p.Parse(prev.Data)
		got, gotErr = p.Parse(curr.Data)
	} else {
		want, wantErr = parse.Parse(prev.Data)
		got, gotErr = parse.Parse(curr.Data)
	}
	if err := cmp.Or(wantErr, gotErr); err != nil {
		return err
	}

	err = comparer.Compare(want, got)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDiff, err)
	}

	return nil
}

func (r *Runner) Save() error {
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
