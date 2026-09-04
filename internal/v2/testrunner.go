package v2

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/tools/txtar"
)

type TestRunner struct {
	t *testing.T
	r *Runner
}

func NewTestRunner(t *testing.T, opts ...Option) *TestRunner {
	file := fmt.Sprintf("testdata/%s.snap", t.Name())
	err := os.MkdirAll(filepath.Dir(file), 0o755)
	if err != nil {
		t.Fatal(err)
	}

	// Init runner from history.
	archive, err := txtar.ParseFile(file)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatal(err)
		}
		archive = new(txtar.Archive)
		archive.Comment = fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	}

	runner := NewRunner(opts...)
	// TODO: remove public...
	runner.Appender = NewLog(archive.Files...)
	t.Cleanup(func() {
		if !runner.Appender.Valid() {
			// TODO: Overwrite?
			t.Fatal("snapshot: out of order")
			return
		}
		if !runner.Appender.Dirty() {
			return
		}
		archive.Files = runner.Appender.All()
		err := os.WriteFile(file, txtar.Format(archive), 0o644)
		if err != nil {
			t.Fatal(err)
		}
	})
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

		req, err := NewRequest(r, t.r.Replacer)
		if err != nil {
			return err
		}
		res, err := NewResponse(w, t.r.Replacer)
		if err != nil {
			return err
		}
		t.Codec(req, NewRequestCodec())
		t.Codec(res, NewResponseCodec())
		return nil
	}

	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		err := fn(rw, r)
		if err != nil {
			t.t.Fatal(err)
		}
	})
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

func (t *TestRunner) Codec(v any, codec Codec) {
	err := t.r.Run(getTypeName(v), v, codec)
	if err != nil {
		t.t.Error(err)
	}
}
