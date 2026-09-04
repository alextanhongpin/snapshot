package v2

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
	return new(RequestCodec)
}

func (e *RequestCodec) Encode(v any) ([]byte, error) {
	r, ok := v.(*Request)
	if !ok {
		return nil, fmt.Errorf("RequestCodec.FormatError: invalid type %T", v)
	}

	return httputil.DumpRequest(r.r, true)
}
func (e *RequestCodec) Kind() string {
	return "http"
}

func (e *RequestCodec) Decode(b []byte) (any, error) {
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
	return asAny(req)
}

type ResponseCodec struct {
}

func NewResponseCodec() *ResponseCodec {
	return new(ResponseCodec)
}

func (e *ResponseCodec) Encode(v any) ([]byte, error) {
	r, ok := v.(*Response)
	if !ok {
		return nil, fmt.Errorf("ResponseCodec.FormatError: invalid type %T", v)
	}

	b, err := httputil.DumpResponse(r.w, true)
	if err != nil {
		return nil, fmt.Errorf("ResponseCodec.FormatError/httputil.DumpResponse: %w", err)
	}
	return b, nil
}

func (e *ResponseCodec) Decode(b []byte) (any, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}
	res, err := NewResponse(r)
	if err != nil {
		return nil, err
	}
	return asAny(res)
}

func (e *ResponseCodec) Kind() string {
	return "http"
}
