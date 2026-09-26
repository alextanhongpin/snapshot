package internal

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
)

type TestRunner struct {
	t        *testing.T
	snapshot *Snapshot
}

func NewTestRunner(t *testing.T, opts ...Option) *TestRunner {
	t.Helper()

	store, err := NewTxtarStore(fmt.Sprintf("testdata/%s.snap", t.Name()))
	if err != nil {
		t.Fatal(err)
	}

	// Init runner from history.
	cfg := DefaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	snapshot := NewSnapshot(store, cfg.CmpOpts...)
	snapshot.Codec = cfg.Codec
	snapshot.Color = cfg.Color
	snapshot.Replacers = cfg.Replacers
	snapshot.Update = cfg.Update

	t.Cleanup(func() {
		t.Helper()

		src, dst := len(store.Source.Files), len(store.Destination.Files)
		if (src == 0 && dst != 0) || cfg.Update {
			err := store.Save()
			if err != nil {
				t.Fatal(err)
			}
		} else if src == dst {
			// Reconciled.
		} else if src < dst {
			// There are more snapshots written than read.
			t.Fatal(ErrOutOfOrder)
		}
	})

	return &TestRunner{
		t:        t,
		snapshot: snapshot,
	}
}

func (r *TestRunner) Text[T any](v T, opts ...cmp.Option) {
	r.t.Helper()
	r.Snap("text", v, opts...)
}

func (r *TestRunner) Struct(v any, opts ...cmp.Option) {
	r.t.Helper()
	r.Snap("struct", v, opts...)
}

func (r *TestRunner) JSONSchema[T any](v T, opts ...cmp.Option) {
	r.t.Helper()
	r.Snap("json", NewTyped(v), opts...)
}

func (r *TestRunner) JSON[T any](v T, opts ...cmp.Option) {
	r.t.Helper()
	r.Snap("json", v, opts...)
}

func (r *TestRunner) YAMLSchema[T any](v T, opts ...cmp.Option) {
	r.t.Helper()
	r.Snap("yaml", NewTyped(v), opts...)
}

func (r *TestRunner) YAML[T any](v T, opts ...cmp.Option) {
	r.t.Helper()
	r.Snap("yaml", v, opts...)
}

func (r *TestRunner) Snap[T any](kind string, v T, opts ...cmp.Option) {
	t := r.t
	t.Helper()

	err := r.snapshot.Snap(getTypeName(v), kind, v, opts...)
	if err != nil {
		_, ok := errors.AsType[*DiffError](err)
		if ok {
			t.Error(err)
		} else {
			t.Fatal(err)
		}
	}
}

func (t *TestRunner) API(w *http.Response, r *http.Request, opts ...cmp.Option) {
	t.t.Helper()
	{
		r, err := NewRequest(r)
		if err != nil {
			t.t.Fatalf("creating NewRequest: %v", err)
		}
		t.Snap("request", r, opts...)
	}
	{
		w, err := NewResponse(w)
		if err != nil {
			t.t.Fatalf("creating NewResponse: %v", err)
		}
		t.Snap("response", w, opts...)
	}
}

func (t *TestRunner) RoundTrip(rt http.RoundTripper) http.RoundTripper {
	t.t.Helper()
	return NewRoundTrip(t, rt)
}

func (r *TestRunner) HTTPFunc(next http.HandlerFunc, opts ...cmp.Option) http.Handler {
	r.t.Helper()
	return r.HTTP(next, opts...)
}

func (tr *TestRunner) HTTP(next http.Handler, opts ...cmp.Option) http.Handler {
	tr.t.Helper()
	fn := func(rw http.ResponseWriter, r *http.Request) error {
		tr.t.Helper()
		br, _, err := ReadRequestBody(r)
		if err != nil {
			return err
		}

		next.ServeHTTP(rw, r)

		// Reset body.
		_, _ = br.Seek(0, io.SeekStart)

		rr, ok := rw.(*httptest.ResponseRecorder)
		if !ok {
			return fmt.Errorf("type %T is not *httptest.ResponseRecorder", rw)
		}
		w := rr.Result()

		_, err = ReadResponseBody(w)
		if err != nil {
			return err
		}

		tr.API(w, r, opts...)
		return nil
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			tr.t.Fatal(err)
		}
	})
}

type dbRecorder[T any] interface {
	Record(method, query string, args ...any) (T, error)
}

func (t *TestRunner) DB[T any](db DBTX, rec dbRecorder[T], opts ...cmp.Option) DBTX {
	t.t.Helper()

	return NewDB(db, recorderFunc(func(method, query string, args ...any) {
		t.t.Helper()
		row, err := rec.Record(method, query, args...)
		if err != nil {
			t.t.Fatal(err)
		}
		t.Snap("yaml", row, opts...)
	}))
}
