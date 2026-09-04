package v2

import (
	"fmt"
	"net/http"
	"testing"
)

type TestRunner struct {
	t *testing.T
	r *Runner
}

func NewTestRunner(t *testing.T, opts ...Option) *TestRunner {
	file := fmt.Sprintf("testdata/%s.snap", t.Name())
	log := NewLog()
	err := log.Read(file)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := log.Write(file); err != nil {
			t.Fatal(err)
			return
		}
	})

	// Init runner from history.
	runner := NewRunner(append(opts, WithAppender(log))...)
	return &TestRunner{
		t: t,
		r: runner,
	}
}

func (r *TestRunner) DB(db DBTX) DBTX {
	return NewDB(db, recorderFunc(func(method, query string, args ...any) {
		r.YAML(&SQL{Method: method, Query: query, Args: args})
	}))
}

func (t *TestRunner) RoundTrip(rt http.RoundTripper) http.RoundTripper {
	return NewRoundTrip(t, rt)
}

func (t *TestRunner) HTTP(next http.Handler) http.Handler {
	return NewHTTP(next, t)
}

func (t *TestRunner) Text(v any) {
	t.Codec(v, NewTextCodec())
}

func (t *TestRunner) JSON(v any) {
	t.Codec(v, NewJSONCodec())
}

func (t *TestRunner) YAML(v any) {
	t.Codec(v, NewYAMLCodec())
}

func (t *TestRunner) Struct(v any) {
	t.Codec(v, NewStructCodec())
}

func (t *TestRunner) API(w *http.Response, r *http.Request) {
	req, err := NewRequest(r, t.r.cfg.Replacer)
	if err != nil {
		t.t.Fatal(err)
	}
	res, err := NewResponse(w, t.r.cfg.Replacer)
	if err != nil {
		t.t.Fatal(err)
	}
	t.Codec(req, NewRequestCodec())
	t.Codec(res, NewResponseCodec())
}

func (t *TestRunner) Codec(v any, codec Codec) {
	err := t.r.Run(getTypeName(v), v, codec)
	if err != nil {
		t.t.Error(err)
	}
}
