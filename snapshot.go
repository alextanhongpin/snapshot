package snapshot

import (
	"net/http"
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

type S struct {
	t *testing.T
	r *internal.Runner
}

func New(t *testing.T, opts ...Option) *S {
	t.Helper()

	opts = append(opts, internal.WithOutputFile(t.Name()))
	r := internal.NewRunner(opts...)
	t.Cleanup(func() {
		if err := r.Save(); err != nil {
			t.Fatal(err)
		}
	})

	return &S{
		t: t,
		r: r,
	}
}

func (s *S) DB(db DBTX, transform func(method, query string, args ...any) (any, error), opts ...Option) DBTX {
	return s.r.DB(db, func(err error) {
		t := s.t
		t.Helper()
		t.Fatal(err)
	}, transform)
}

func (s *S) Text(v any, opts ...Option) {
	if err := s.r.Text(v, opts...); err != nil {
		t := s.t
		t.Helper()
		t.Fatal(err)
	}
}

func (s *S) Struct(v any, opts ...Option) {
	if err := s.r.Struct(v, opts...); err != nil {
		t := s.t
		t.Helper()
		t.Fatal(err)
	}
}

func (s *S) Snap(v any, opts ...Option) {
	if err := s.r.Snap(v, opts...); err != nil {
		t := s.t
		t.Helper()
		t.Fatal(err)
	}
}

func (s *S) JSON(v any, opts ...Option) {
	if err := s.r.JSON(v, opts...); err != nil {
		t := s.t
		t.Helper()
		t.Fatal(err)
	}
}

func (s *S) YAML(v any, opts ...Option) {
	if err := s.r.YAML(v, opts...); err != nil {
		t := s.t
		t.Helper()
		t.Fatal(err)
	}
}

func (s *S) HTTPFunc(next http.HandlerFunc, opts ...Option) http.Handler {
	return s.HTTP(http.HandlerFunc(next))
}

func (s *S) HTTP(next http.Handler, opts ...Option) http.Handler {
	return s.r.HTTP(next, func(err error) {
		t := s.t
		t.Helper()
		t.Fatal(err)
	}, opts...)
}

func (s *S) RoundTrip(rt http.RoundTripper, opts ...Option) http.RoundTripper {
	return s.r.RoundTrip(rt, opts...)
}
