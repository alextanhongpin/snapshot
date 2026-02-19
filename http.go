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
	opt := runner.options.Clone().apply(opts...)
	fn := func(w http.ResponseWriter, r *http.Request) error {
		rb, err := internal.ReadRequestBody(r)
		if err != nil {
			return err
		}

		next.ServeHTTP(w, r)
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

		o := opt.build()
		masker := o.masker.(*internal.Masker)
		ro := o.Clone().apply(WithName("request"))
		wo := o.Clone().apply(WithName("response"))
		return cmp.Or(
			runner.snap(internal.NewRequest(r), ro),
			runner.snap(internal.NewResponse(resp), wo),
			masker.Err(),
		)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t := runner.t
		if err := fn(w, r); err != nil {
			t.Fatal(err)
		}
	})
}
