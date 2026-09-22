package internal

import (
	"fmt"
	"net/http"
	"testing"
)

type TestRunner struct {
	t *testing.T
	r *Runner
	c *Config
}

func NewTestRunner(t *testing.T, opts ...Option) *TestRunner {
	t.Helper()

	file := fmt.Sprintf("testdata/%s.snap", t.Name())

	// Init runner from history.
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	log := NewLog()
	if !cfg.Overwrite {
		err := log.Read(file)
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		if err := log.Write(file); err != nil {
			t.Fatal(err)
			return
		}
	})

	cfg.Appender = log
	return &TestRunner{
		c: cfg,
		r: NewRunner(cfg),
		t: t,
	}
}

type dbRecorder interface {
	Record(method, query string, args ...any) (any, error)
}

func (t *TestRunner) DB(db DBTX, rec dbRecorder) DBTX {
	t.t.Helper()

	return NewDB(db, recorderFunc(func(method, query string, args ...any) {
		row, err := rec.Record(method, query, args...)
		if err != nil {
			t.t.Fatal(err)
		}
		t.YAML(row)
	}))
}

func (t *TestRunner) RoundTrip(rt http.RoundTripper) http.RoundTripper {
	t.t.Helper()

	return NewRoundTrip(t, rt)
}

func (t *TestRunner) HTTP(next http.Handler) http.Handler {
	t.t.Helper()

	return NewHTTP(next, t)
}

func (t *TestRunner) HTTPFunc(next func(w http.ResponseWriter, r *http.Request)) http.Handler {
	t.t.Helper()

	return NewHTTP(http.HandlerFunc(next), t)
}

func (t *TestRunner) Text(v any) {
	t.t.Helper()

	codec := NewTextCodec()
	codec.BaseCodec = t.buildBaseCodec(v)
	t.Codec(v, codec)
}

func (t *TestRunner) JSON[T any](v T) {
	t.t.Helper()

	codec := NewJSONCodec[*Typed[T]]()
	codec.BaseCodec = t.buildBaseCodec(v)
	t.Codec(NewTyped(v), codec)
}

func (t *TestRunner) YAML[T any](v T) {
	t.t.Helper()

	codec := NewYAMLCodec[*Typed[T]]()
	codec.BaseCodec = t.buildBaseCodec(v)
	t.Codec(NewTyped(v), codec)
}

func (t *TestRunner) Struct(v any) {
	t.t.Helper()

	codec := NewStructCodec()
	codec.BaseCodec = t.buildBaseCodec(v)
	t.Codec(v, codec)
}

func (t *TestRunner) API(w *http.Response, r *http.Request) {
	t.t.Helper()

	{
		r := NewRequest(r)
		codec := NewRequestCodec()
		codec.BaseCodec = t.buildBaseCodec(r)
		t.Codec(r, codec)
	}

	{
		w := NewResponse(w)
		codec := NewResponseCodec()
		codec.BaseCodec = t.buildBaseCodec(w)
		t.Codec(w, codec)
	}
}

func (t *TestRunner) buildBaseCodec(v any) BaseCodec {
	cfg := t.c.Clone()
	opts := cfg.Registry.Get(v)
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg.BaseCodec
}

func (t *TestRunner) Codec[T any](v T, codec Codec[T]) {
	t.t.Helper()

	err := t.r.Run(getTypeName(v), v, codec)
	if err != nil {
		t.t.Error(err)
	}
}
