package snapshot

import (
	"bytes"
	"cmp"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/alextanhongpin/snapshot/internal"
)

func (runner *Runner) HTTP(next http.Handler, opts ...Options) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) error {
		rb, err := internal.ReadRequestBody(r)
		if err != nil {
			return err
		}

		next.ServeHTTP(w, r)
		// Reset body.
		r.Body = io.NopCloser(bytes.NewReader(rb))

		rr, ok := w.(*httptest.ResponseRecorder)
		if !ok {
			return errors.New("not *httptest.ResponseRecorder")
		}
		resp := rr.Result()
		resp.Request = r

		_, err = internal.ReadResponseBody(resp)
		if err != nil {
			return err
		}

		opt := runner.options.Clone().apply(opts...)
		return cmp.Or(
			runner.snap(internal.NewRequest(r), opt.apply(WithKind("request.http"))),
			runner.snap(internal.NewResponse(resp), opt.apply(WithKind("response.http"))),
		)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := runner.t
		t.Helper()

		if err := fn(w, r); err != nil {
			t.Fatal(err)
		}
	})
}
