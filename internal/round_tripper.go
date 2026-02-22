package internal

import (
	"bytes"
	"cmp"
	"io"
	"net/http"
)

// RoundTripper is a struct that holds a testing object and a slice of options.
type RoundTripper struct {
	r    *Runner
	rt   http.RoundTripper
	opts []Options
}

// RoundTrip is a function that takes a testing object and a variadic list of options.
// It returns a new RoundTripper instance with these values.
func NewRoundTrip(r *Runner, rt http.RoundTripper, opts ...Options) *RoundTripper {
	return &RoundTripper{
		r:    r,
		rt:   cmp.Or(rt, http.DefaultTransport),
		opts: opts,
	}
}

// RoundTrip is a method on the RoundTripper struct that takes an HTTP request.
// It clones the request, sends the request to the default transport, dumps the response, and then returns the response and any error.
func (rt *RoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	// Copy the body.
	b, err := ReadRequestBody(r)
	if err != nil {
		return nil, err
	}

	// Send the request to the default transport.
	w, err := rt.rt.RoundTrip(r)
	r.Body = io.NopCloser(bytes.NewReader(b))

	runner := rt.r

	// Dump the response.
	opt := runner.options.with(rt.opts...)
	if err := cmp.Or(
		runner.snap(NewRequest(r), opt.with(WithKind("request.http"))),
		runner.snap(NewResponse(w), opt.with(WithKind("response.http"))),
		runner.visitErr(opt.kv, ComparerName, "ignore"),
		runner.visitErr(opt.kv, MaskerName, "masked"),
	); err != nil {
		return nil, err
	}

	return w, err
}
