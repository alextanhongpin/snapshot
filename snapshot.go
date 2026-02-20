package snapshot

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"log"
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
	Format(v any, kind string) ([]byte, error)
}

type parser interface {
	Parse(b []byte, kind string) (any, error)
}

type transformer interface {
	Transform(v any) error
}

type Runner struct {
	dest     string
	ignored  map[string]bool
	masked   map[string]bool
	options  *options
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
		masked:  make(map[string]bool),
		ignored: make(map[string]bool),
	}
	r.options.notify = func(name, data string) {
		switch name {
		case "masker":
			r.masked[data] = true
		case "comparer":
			r.ignored[data] = true
		default:
			log.Fatalf("unhandled notify event: %s", name)
		}
	}
	err := r.init()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		t.Helper()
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
	return cmp.Or(
		r.removedErr(),
		r.visitErr("mask", r.masked),
		r.visitErr("ignore", r.ignored),
	)
}

func (r *Runner) removedErr() error {
	snap := len(r.snapshot.Files)
	recv := len(r.received.Files)
	if snap > recv {
		archive := &txtar.Archive{
			Comment: []byte("Additional snapshot found"),
			Files:   r.snapshot.Files[recv:],
		}
		b := txtar.Format(archive)
		return errors.New(string(b))
	}
	return nil
}

func (r *Runner) visitErr(label string, m map[string]bool) error {
	var res []string
	for k, v := range m {
		if v {
			continue
		}
		res = append(res, k)
	}
	if len(res) == 0 {
		return nil
	}
	sort.Strings(res)
	return fmt.Errorf("%w: %s %s", ErrNotFound, label, strings.Join(res, ", "))
}

func (r *Runner) Snap(v any, opts ...Options) {
	t := r.t
	t.Helper()

	opt := r.options.Clone().apply(opts...)
	err := r.snap(v, opt)
	if err != nil {
		t.Fatal(err)
	}
}

func (r *Runner) snap(v any, opts *options) error {
	opts = opts.apply(opts.registry.Get(v)...).build()
	setMap(r.masked, false, append(opts.maskFields, opts.maskPaths...)...)
	setMap(r.ignored, false, append(opts.ignoreFields, opts.ignorePaths...)...)

	comparer := opts.comparer
	filter := opts.filter
	formatter := opts.formatter
	kind := opts.kind
	mask := opts.masker
	name := cmp.Or(opts.name, getTypeName(v))
	parse := opts.parser

	if err := mask.Transform(&v); err != nil {
		return err
	}

	b, err := formatter.Format(v, kind)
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
		setMap(r.masked, true, append(opts.maskFields, opts.maskPaths...)...)
		setMap(r.ignored, true, append(opts.ignoreFields, opts.ignorePaths...)...)

		return nil
	}

	prev := r.snapshot.Files[i]
	if prev.Name != curr.Name {
		return fmt.Errorf("%w: want %q, got %q", ErrOutOfOrder, prev.Name, curr.Name)
	}

	want, wantErr := parse.Parse(prev.Data, kind)
	got, gotErr := parse.Parse(curr.Data, kind)
	if err := cmp.Or(wantErr, gotErr); err != nil {
		return err
	}

	return comparer.Compare(want, got)
}

func (r *Runner) Save() error {
	if r.options.artifact {
		dest := r.t.ArtifactDir() + "/" + r.t.Name() + ".snap"
		err := os.WriteFile(dest, txtar.Format(r.snapshot), 0644)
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

func setMap(m map[string]bool, value bool, fields ...string) {
	for _, f := range fields {
		m[f] = m[f] || value
	}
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
