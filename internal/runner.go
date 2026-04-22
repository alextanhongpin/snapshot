package internal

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
	"time"

	"golang.org/x/tools/txtar"
)

type Runner struct {
	archive *txtar.Archive
	set     *Set[string]
	offset  int
	options *options
	start   int
}

func NewRunner(opts ...Options) *Runner {
	r := &Runner{
		options: NewOptions().apply(opts...),
	}
	r.init()
	return r
}

func (r *Runner) Err() error {
	return cmp.Or(
		r.removedErr(),
		r.visitErr(r.set),
	)
}

func (r *Runner) Text(v any, options ...Options) error {
	opts := r.options.with(options...)
	if err := r.snap(v, opts.with(WithEncoder(new(TextEncoder)))); err != nil {
		return err
	}

	return r.visitErr(opts.set)
}

func (r *Runner) JSON(v any, options ...Options) error {
	opts := r.options.with(options...)
	if err := r.snap(v, opts.with(WithEncoder(new(JSONEncoder)))); err != nil {
		return err
	}

	return r.visitErr(opts.set)
}

func (r *Runner) YAML(v any, options ...Options) error {
	opts := r.options.with(options...)
	if err := r.snap(v, opts.with(WithEncoder(new(YAMLEncoder)))); err != nil {
		return err
	}

	return r.visitErr(opts.set)
}

func (r *Runner) Save() error {
	if err := r.Err(); err != nil {
		return err
	}
	if dir := r.options.artifactDir; dir != "" {
		file := cmp.Or(r.options.outputFile, time.Now().Format(time.DateOnly))
		dest := filepath.Join(dir, file+".snap")
		err := os.WriteFile(dest, txtar.Format(r.archive), 0644)
		if err != nil {
			return err
		}
	}

	// TODO: dry-run?

	ok := r.options.update || r.start < r.offset
	if !ok {
		return nil
	}

	r.options.update = false

	return cmp.Or(
		// Create directory.
		os.MkdirAll(filepath.Dir(r.Path()), 0700),

		// Write file.
		os.WriteFile(r.Path(), txtar.Format(r.archive), 0644),
	)
}

func (r *Runner) Path() string {
	dir := r.options.outputDir
	file := cmp.Or(r.options.outputFile, time.Now().Format(time.DateOnly))
	return filepath.Join(dir, file+".snap")
}

func (runner *Runner) HTTP(next http.Handler, callback func(error), options ...Options) http.Handler {
	fn := func(rw http.ResponseWriter, r *http.Request) error {
		br, _, err := ReadRequestBody(r)
		if err != nil {
			return err
		}

		next.ServeHTTP(rw, r)
		// Reset body.
		_, _ = br.Seek(0, io.SeekStart)

		rr, ok := rw.(*httptest.ResponseRecorder)
		if !ok {
			return errors.New("not *httptest.ResponseRecorder")
		}
		w := rr.Result()

		_, err = ReadResponseBody(w)
		if err != nil {
			return err
		}

		opts := runner.options.with(options...)
		return cmp.Or(
			runner.snap(NewRequest(r), opts.with(WithEncoder(new(RequestEncoder)))),
			runner.snap(NewResponse(w), opts.with(WithEncoder(new(ResponseEncoder)))),
			// VisitErr must be specified separately because this requires two snap
			// request.
			runner.visitErr(opts.set),
		)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			callback(err)
		}
	})
}

func (r *Runner) RoundTrip(rt http.RoundTripper, opts ...Options) http.RoundTripper {
	return NewRoundTrip(r, rt, opts...)
}

func (r *Runner) DB(db DBTX, callback func(error), transformer func(method, query string, args ...any) (any, error), opts ...Options) DBTX {
	return NewDB(db, recorderFunc(func(method, query string, args ...any) {
		v, err := transformer(method, query, args...)
		if err != nil {
			callback(err)
			return
		}
		if err := r.YAML(v, opts...); err != nil {
			callback(err)
		}
	}))
}

func (r *Runner) removedErr() error {
	if r.start > r.offset {
		archive := &txtar.Archive{
			Comment: []byte("Additional snapshot found"),
			Files:   r.archive.Files[r.offset:],
		}
		b := txtar.Format(archive)
		return errors.New(string(b))
	}
	return nil
}

func (r *Runner) visitErr(set *Set[string]) error {
	res := set.Slice()
	if len(res) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrNotFound, strings.Join(res, ", "))
}

func (r *Runner) Dump(v any, options ...Options) (txtar.File, error) {
	opts := r.options.
		with(options...).
		with(r.options.registry.Get(v)...).
		build()

	return r.dump(v, opts)
}

func (r *Runner) Compare(prev, curr txtar.File, options ...Options) error {
	opts := r.options.with(options...).build()
	return r.compare(prev, curr, opts)
}

func newTxtar(comment []byte) *txtar.Archive {
	a := new(txtar.Archive)
	a.Comment = comment
	return a
}

func (r *Runner) loadOrCreate() *txtar.Archive {
	comment := fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	// Update.
	if r.options.update {
		return newTxtar(comment)
	}

	// Load.
	a, err := txtar.ParseFile(r.Path())
	if errors.Is(err, os.ErrNotExist) {
		// Create.
		return newTxtar(comment)
	}
	if err != nil {
		panic(err)
	}

	return a
}

func (r *Runner) init() {
	a := r.loadOrCreate()
	r.archive = a
	r.start = len(a.Files)

	// Separate global and local sets.
	// Global sets checks are defered at the end of t.Cleanup.
	// Local sets ensures keys specified per operation is used immediately.

	// Global.
	r.set = r.options.set

	// Local.
	r.options.set = NewSet[string]()

	notify := r.options.notify
	r.options.notify = func(key string) {
		// Remove global.
		notify(key)

		// Remove local.
		r.options.set.Remove(key)
	}
}

func (r *Runner) snap(v any, opts *options) error {
	opts = opts.with(r.options.registry.Get(v)...).build()
	curr, err := r.dump(v, opts)
	if err != nil {
		return err
	}

	if opts.writer != nil {
		_, err := opts.writer.Write(append(curr.Data, '\n'))
		if err != nil {
			return err
		}
	}

	var prev txtar.File
	r.offset++
	if r.offset > r.start {
		r.archive.Files = append(r.archive.Files, curr)
		prev = curr
	} else {
		prev = r.archive.Files[r.offset-1]
	}

	return r.compare(prev, curr, opts)
}

func (r *Runner) dump(v any, opts *options) (txtar.File, error) {
	filter := opts.filter
	encoder := opts.encoder
	kind := encoder.Kind()
	mask := opts.masker
	name := cmp.Or(opts.name, getTypeName(v))

	if err := mask.Transform(&v); err != nil {
		return txtar.File{}, err
	}

	b, err := encoder.Encode(v)
	if err != nil {
		return txtar.File{}, err
	}

	return txtar.File{
		Name: name + "." + kind,
		Data: bytes.TrimSpace(filter.Filter(b)),
	}, nil
}

func (r *Runner) compare(prev, curr txtar.File, opts *options) error {
	comparer := opts.comparer
	encoder := opts.encoder

	want, wantErr := encoder.Decode(prev.Data)
	got, gotErr := encoder.Decode(curr.Data)
	err := cmp.Or(wantErr, gotErr)
	if err != nil {
		return err
	}

	if prev.Name != curr.Name {
		return fmt.Errorf("%w: want %q, got %q", ErrOutOfOrder, prev.Name, curr.Name)
	}

	return comparer.Compare(want, got)
}
