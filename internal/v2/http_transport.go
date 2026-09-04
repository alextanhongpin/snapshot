package v2

import (
	"bytes"
	"cmp"
	"io"
	"net/http"
)

// RoundTripper is a struct that holds a testing object and a slice of options.
type RoundTripper struct {
	tr      *TestRunner
	rt      http.RoundTripper
	options []Option
}

// RoundTrip is a function that takes a testing object and a variadic list of options.
// It returns a new RoundTripper instance with these values.
func NewRoundTrip(tr *TestRunner, rt http.RoundTripper, options ...Option) *RoundTripper {
	return &RoundTripper{
		tr:      tr,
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

	req, err := NewRequest(r, rt.tr.r.Replacer)
	if err != nil {
		return nil, err
	}
	res, err := NewResponse(w, rt.tr.r.Replacer)
	if err != nil {
		return nil, err
	}
	// Dump the response.
	rt.tr.Codec(req, NewRequestCodec())
	rt.tr.Codec(res, NewResponseCodec())

	return w, err
}
