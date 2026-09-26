package internal

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httputil"
)

var (
	_ Codec = (*RequestCodec)(nil)
	_ Codec = (*ResponseCodec)(nil)
)

type RequestCodec struct {
}

func NewRequestCodec() *RequestCodec {
	return &RequestCodec{}
}

func (c *RequestCodec) Encode(v any) ([]byte, error) {
	r, ok := v.(*Request)
	if !ok {
		return nil, fmt.Errorf("value %v of type %T is not *Request", v, v)
	}
	return httputil.DumpRequest(r.r, true)
}

func (c *RequestCodec) Decode(b []byte, v any) error {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return err
	}
	req, err := NewRequest(r)
	if err != nil {
		return err
	}
	// Do not compare content-length.
	req.Header.Del("Content-Length")
	return SetAny(v, *req)
}

func (c *RequestCodec) Ext() string {
	return ".http"
}

type ResponseCodec struct {
}

func NewResponseCodec() *ResponseCodec {
	return &ResponseCodec{}
}

func (c *ResponseCodec) Encode(v any) ([]byte, error) {
	r, ok := v.(*Response)
	if !ok {
		return nil, fmt.Errorf("value %v of type %T is not *Response", v, v)
	}
	return httputil.DumpResponse(r.w, true)
}

func (c *ResponseCodec) Decode(b []byte, v any) error {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return err
	}

	w, err := NewResponse(r)
	if err != nil {
		return err
	}
	// Do not compare content-length.
	w.Header.Del("Content-Length")
	return SetAny(v, *w)
}

func (c *ResponseCodec) Ext() string {
	return ".http"
}
