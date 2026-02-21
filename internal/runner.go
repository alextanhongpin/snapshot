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

// TODO: Remove the testing.T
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

func (r *Runner) Snap(v any, opts ...Options) error {
	opt := r.options.with(opts...)
	return r.snap(v, opt)
}

func (r *Runner) snap(v any, opts *options) error {
	opts = opts.with(opts.registry.Get(v)...).build()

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

	var prev txtar.File
	i := len(r.received.Files)
	r.received.Files = append(r.received.Files, curr)
	if len(r.snapshot.Files) < len(r.received.Files) {
		prev = curr
	} else {
		prev = r.snapshot.Files[i]
	}

	if prev.Name != curr.Name {
		return fmt.Errorf("%w: want %q, got %q", ErrOutOfOrder, prev.Name, curr.Name)
	}

	want, wantErr := parse.Parse(prev.Data, kind)
	got, gotErr := parse.Parse(curr.Data, kind)
	if err := cmp.Or(wantErr, gotErr); err != nil {
		return err
	}

	if err := comparer.Compare(want, got); err != nil {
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

func (runner *Runner) HTTP(next http.Handler, callback func(error), opts ...Options) http.Handler {
	fn := func(rw http.ResponseWriter, r *http.Request) error {
		rb, err := ReadRequestBody(r)
		if err != nil {
			return err
		}

		next.ServeHTTP(rw, r)
		// Reset body.
		r.Body = io.NopCloser(bytes.NewReader(rb))

		rr, ok := rw.(*httptest.ResponseRecorder)
		if !ok {
			return errors.New("not *httptest.ResponseRecorder")
		}
		w := rr.Result()

		_, err = ReadResponseBody(w)
		if err != nil {
			return err
		}

		opt := runner.options.with(opts...)
		return cmp.Or(
			runner.snap(NewRequest(r), opt.with(WithKind("request.http"))),
			runner.snap(NewResponse(w), opt.with(WithKind("response.http"))),
		)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callback(fn(w, r))
	})
}

func (runner *Runner) RoundTrip(rt http.RoundTripper, opts ...Options) http.RoundTripper {
	return NewRoundTrip(runner, rt, opts...)
}

// RoundTripper is a struct that holds a testing object and a slice of options.
type RoundTripper struct {
	r    *Runner
	rt   http.RoundTripper
	opts []Options
}

// RoundTrip is a function that takes a testing object and a variadic list of options.
// It returns a new RoundTripper instance with these values.
func NewRoundTrip(r *Runner, rt http.RoundTripper, opts ...Options) *RoundTripper {
	return &RoundTripper{
		r:    r,
		rt:   cmp.Or(rt, http.DefaultTransport),
		opts: opts,
	}
}

// RoundTrip is a method on the RoundTripper struct that takes an HTTP request.
// It clones the request, sends the request to the default transport, dumps the response, and then returns the response and any error.
func (rt *RoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	// Copy the body.
	b, err := ReadRequestBody(r)
	if err != nil {
		return nil, err
	}

	// Send the request to the default transport.
	w, err := rt.rt.RoundTrip(r)
	r.Body = io.NopCloser(bytes.NewReader(b))

	runner := rt.r
	// Dump the response.
	opt := runner.options.Clone().apply(rt.opts...)
	if err := cmp.Or(
		runner.snap(NewRequest(r), opt.apply(WithKind("request.http"))),
		runner.snap(NewResponse(w), opt.apply(WithKind("response.http"))),
	); err != nil {
		return nil, err
	}

	return w, err
}
