package internal

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"testing"
)

type TestRunner struct {
	c *Config
	r *Runner
	t *testing.T
}

func NewTestRunner(t *testing.T, opts ...Option) *TestRunner {
	t.Helper()

	// The artifact is a single file.
	file := fmt.Sprintf("testdata/%s.snap", t.Name())

	// Init runner from history.
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	store := NewTxtarStore()
	if cfg.Update {
		_ = os.RemoveAll(file)
	}
	err := store.Read(file)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := store.Write(file); err != nil {
			t.Fatal(err)
			return
		}
	})

	cfg.Store = store
	return &TestRunner{
		c: cfg,
		r: NewRunner(cfg),
		t: t,
	}
}

type dbRecorder[T any] interface {
	Record(method, query string, args ...any) (T, error)
}

func (t *TestRunner) DB[T any](db DBTX, rec dbRecorder[T]) DBTX {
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
	t.Codec(getTypeName(v), v, codec)
}

func (t *TestRunner) JSONSchema[T any](v T) {
	t.t.Helper()

	codec := NewJSONCodec[Typed[T]]()
	t.Codec(getTypeName(v), *NewTyped(v), codec)
}

func (t *TestRunner) JSON[T any](v T) {
	t.t.Helper()

	codec := NewJSONCodec[T]()
	t.Codec(getTypeName(v), v, codec)
}

func (t *TestRunner) YAMLSchema[T any](v T) {
	t.t.Helper()

	codec := NewYAMLCodec[Typed[T]]()
	t.Codec(getTypeName(v), *NewTyped(v), codec)
}

func (t *TestRunner) YAML[T any](v T) {
	t.t.Helper()

	codec := NewYAMLCodec[T]()
	t.Codec(getTypeName(v), v, codec)
}

func (t *TestRunner) Struct(v any) {
	t.t.Helper()

	codec := NewStructCodec()
	t.Codec(getTypeName(v), v, codec)
}

func (t *TestRunner) API(w *http.Response, r *http.Request) {
	t.t.Helper()

	{
		r, err := NewRequest(r)
		if err != nil {
			t.t.Fatalf("creating NewRequest: %v", err)
		}
		codec := NewRequestCodec()
		t.Codec(getTypeName(r), r, codec)
	}

	{
		w, err := NewResponse(w)
		if err != nil {
			t.t.Fatalf("creating NewResponse: %v", err)
		}
		codec := NewResponseCodec()
		t.Codec(getTypeName(w), w, codec)
	}
}

func (t *TestRunner) Codec[T any](name string, v T, codec Codec[T]) {
	t.t.Helper()

	err := t.r.Run(name, v, codec)
	if err != nil {
		_, ok := errors.AsType[*DiffError](err)
		if ok {
			t.t.Error(err)
		} else {
			t.t.Fatal(err)
		}
	}
}
