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

func New(t *testing.T, opts ...Options) *S {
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

func (s *S) DB(db DBTX, transform func(method, query string, args ...any) (any, error), opts ...Options) DBTX {
	t := s.t
	t.Helper()

	return s.r.DB(db, transform, func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	})
}

func (s *S) Text(v any, opts ...Options) {
	t := s.t
	t.Helper()

	if err := s.r.Text(v, opts...); err != nil {
		t.Fatal(err)
	}
}

func (s *S) JSON(v any, opts ...Options) {
	t := s.t
	t.Helper()

	if err := s.r.JSON(v, opts...); err != nil {
		t.Fatal(err)
	}
}

func (s *S) YAML(v any, opts ...Options) {
	t := s.t
	t.Helper()

	if err := s.r.YAML(v, opts...); err != nil {
		t.Fatal(err)
	}
}

func (s *S) HTTPFunc(next http.HandlerFunc, opts ...Options) http.Handler {
	return s.HTTP(http.HandlerFunc(next))
}

func (s *S) HTTP(next http.Handler, opts ...Options) http.Handler {
	t := s.t
	t.Helper()

	h, done := s.r.HTTP(next, opts...)
	defer func() {
		if err := done(); err != nil {
			t.Fatal(err)
		}
	}()
	return h
}

func (s *S) RoundTrip(rt http.RoundTripper, opts ...Options) http.RoundTripper {
	return s.r.RoundTrip(rt, opts...)
}
