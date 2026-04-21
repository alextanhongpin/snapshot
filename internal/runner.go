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
	"sort"
	"strings"
	"time"

	"golang.org/x/tools/txtar"
)

type Runner struct {
	kv       KV
	options  *options
	received *txtar.Archive
	snapshot *txtar.Archive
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
		r.visitErr(r.kv, ComparerName, "ignore"),
		r.visitErr(r.kv, MaskerName, "masked"),
	)
}

func (r *Runner) Text(v any, options ...Options) error {
	opts := r.options.with(options...)
	if err := r.snap(v, opts.with(WithEncoder(new(TextEncoder)))); err != nil {
		return err
	}

	return cmp.Or(
		r.visitErr(opts.kv, ComparerName, "ignore"),
		r.visitErr(opts.kv, MaskerName, "masked"),
	)
}

func (r *Runner) JSON(v any, options ...Options) error {
	opts := r.options.with(options...)
	if err := r.snap(v, opts.with(WithEncoder(new(JSONEncoder)))); err != nil {
		return err
	}

	return cmp.Or(
		r.visitErr(opts.kv, ComparerName, "ignore"),
		r.visitErr(opts.kv, MaskerName, "masked"),
	)
}

func (r *Runner) YAML(v any, options ...Options) error {
	opts := r.options.with(options...)
	if err := r.snap(v, opts.with(WithEncoder(new(YAMLEncoder)))); err != nil {
		return err
	}

	return cmp.Or(
		r.visitErr(opts.kv, ComparerName, "ignore"),
		r.visitErr(opts.kv, MaskerName, "masked"),
	)
}

func (r *Runner) Save() error {
	if err := r.Err(); err != nil {
		return err
	}
	if dir := r.options.artifactDir; dir != "" {
		file := cmp.Or(r.options.outputFile, time.Now().Format(time.DateOnly))
		dest := filepath.Join(dir, file+".snap")
		err := os.WriteFile(dest, txtar.Format(r.snapshot), 0644)
		if err != nil {
			return err
		}
	}

	// TODO: dry-run?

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
		os.MkdirAll(filepath.Dir(r.Path()), 0700),

		// Write file.
		os.WriteFile(r.Path(), txtar.Format(r.snapshot), 0644),
	)
}

func (r *Runner) Path() string {
	dir := r.options.outputDir
	file := cmp.Or(r.options.outputFile, time.Now().Format(time.DateOnly))
	return filepath.Join(dir, file+".snap")
}

func (runner *Runner) HTTP(next http.Handler, options ...Options) (http.Handler, func() error) {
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
			runner.visitErr(opts.kv, ComparerName, "ignore"),
			runner.visitErr(opts.kv, MaskerName, "masked"),
		)
	}

	var err error
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			err = fn(w, r)
		}), func() error {
			return err
		}
}

func (r *Runner) RoundTrip(rt http.RoundTripper, opts ...Options) http.RoundTripper {
	return NewRoundTrip(r, rt, opts...)
}

func (r *Runner) DB(db DBTX, transformer func(method, query string, args ...any) (any, error), callback func(error), opts ...Options) DBTX {
	return NewDB(db, recorderFunc(func(method, query string, args ...any) {
		v, err := transformer(method, query, args...)
		if err != nil {
			callback(err)
			return
		}
		err = r.YAML(v, opts...)
		if err != nil {
			callback(err)
		}
	}))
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

func (r *Runner) visitErr(kv KV, key, msg string) error {
	res := kv.Values(key)
	if len(res) == 0 {
		return nil
	}
	sort.Strings(res)
	return fmt.Errorf("%w: %s %s", ErrNotFound, msg, strings.Join(res, ", "))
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

func (r *Runner) init() {
	a, err := txtar.ParseFile(r.Path())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		panic(err)
	}

	comment := fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	if a == nil || r.options.update {
		a = newTxtar(comment)
	}

	r.snapshot = a
	r.received = newTxtar(comment)

	r.kv = r.options.kv
	r.options.kv = NewKV()
	notify := r.options.notify
	r.options.notify = func(name, data string) {
		notify(name, data)
		r.options.kv.Remove(name, data)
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
	i := len(r.received.Files)
	r.received.Files = append(r.received.Files, curr)
	if len(r.snapshot.Files) < len(r.received.Files) {
		prev = curr
	} else {
		prev = r.snapshot.Files[i]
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
