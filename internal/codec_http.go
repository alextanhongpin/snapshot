package internal

import (
	"bufio"
	"bytes"
	"net/http"
	"net/http/httputil"
)

var (
	_ Codec[*Request]  = (*RequestCodec)(nil)
	_ Codec[*Response] = (*ResponseCodec)(nil)
)

type RequestCodec struct {
}

func NewRequestCodec() *RequestCodec {
	return &RequestCodec{}
}

func (c *RequestCodec) Encode(r *Request) ([]byte, error) {
	return httputil.DumpRequest(r.r, true)
}

func (c *RequestCodec) Decode(b []byte) (*Request, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return nil, err
	}
	req, err := NewRequest(r)
	if err != nil {
		return nil, err
	}
	// Do not compare content-length.
	req.Header.Del("Content-Length")
	return req, nil
}

func (c *RequestCodec) Kind() string {
	return "http"
}

type ResponseCodec struct {
}

func NewResponseCodec() *ResponseCodec {
	return &ResponseCodec{}
}

func (c *ResponseCodec) Encode(r *Response) ([]byte, error) {
	return httputil.DumpResponse(r.w, true)
}

func (c *ResponseCodec) Decode(b []byte) (*Response, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}

	w, err := NewResponse(r)
	if err != nil {
		return nil, err
	}
	// Do not compare content-length.
	w.Header.Del("Content-Length")
	return w, nil
}

func (c *ResponseCodec) Kind() string {
	return "http"
}
