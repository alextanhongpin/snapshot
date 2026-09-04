package v2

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
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	cfg.Appender = log
	return &TestRunner{
		c: cfg,
		r: NewRunner(cfg),
		t: t,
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
	codec := NewTextCodec()
	codec.BaseCodec = t.buildBaseCodec(v)
	t.Codec(v, codec)
}

func (t *TestRunner) JSON(v any) {
	codec := NewJSONCodec()
	codec.BaseCodec = t.buildBaseCodec(v)
	t.Codec(v, codec)
}

func (t *TestRunner) YAML(v any) {
	codec := NewYAMLCodec()
	codec.BaseCodec = t.buildBaseCodec(v)
	t.Codec(v, codec)
}

func (t *TestRunner) Struct(v any) {
	codec := NewStructCodec()
	codec.BaseCodec = t.buildBaseCodec(v)
	t.Codec(v, codec)
}

func (t *TestRunner) API(w *http.Response, r *http.Request) {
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

func (t *TestRunner) Codec(v any, codec Codec) {
	err := t.r.Run(getTypeName(v), v, codec)
	if err != nil {
		t.t.Error(err)
	}
}
