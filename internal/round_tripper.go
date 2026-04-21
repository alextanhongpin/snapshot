package internal

import (
	"bytes"
	"cmp"
	"io"
	"net/http"
)

// RoundTripper is a struct that holds a testing object and a slice of options.
type RoundTripper struct {
	r       *Runner
	rt      http.RoundTripper
	options []Options
}

// RoundTrip is a function that takes a testing object and a variadic list of options.
// It returns a new RoundTripper instance with these values.
func NewRoundTrip(r *Runner, rt http.RoundTripper, options ...Options) *RoundTripper {
	return &RoundTripper{
		r:       r,
		rt:      cmp.Or(rt, http.DefaultTransport),
		options: options,
	}
}

// RoundTrip is a method on the RoundTripper struct that takes an HTTP request.
// It clones the request, sends the request to the default transport, dumps the response, and then returns the response and any error.
func (rt *RoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	// Copy the body.
	_, b, err := ReadRequestBody(r)
	if err != nil {
		return nil, err
	}

	// Send the request to the default transport.
	w, err := rt.rt.RoundTrip(r)
	r.Body = io.NopCloser(bytes.NewReader(b))

	runner := rt.r

	// Dump the response.
	opts := rt.r.options.with(rt.options...)
	if err := cmp.Or(
		runner.snap(NewRequest(r), opts.with(WithEncoder(new(RequestEncoder)))),
		runner.snap(NewResponse(w), opts.with(WithEncoder(new(ResponseEncoder)))),
		runner.visitErr(opts.kv, ComparerName, "ignore"),
		runner.visitErr(opts.kv, MaskerName, "masked"),
	); err != nil {
		return nil, err
	}

	return w, err
}
