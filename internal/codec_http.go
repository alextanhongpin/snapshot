package internal

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
)

var (
	_ Codec = (*RequestCodec)(nil)
	_ Codec = (*ResponseCodec)(nil)
)

type RequestCodec struct {
	BaseCodec
}

func NewRequestCodec() *RequestCodec {
	return &RequestCodec{}
}

func (c *RequestCodec) Encode(v any) ([]byte, error) {
	r, ok := v.(*Request)
	if !ok {
		return nil, fmt.Errorf("RequestCodec.FormatError: invalid type %T", v)
	}

	b, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}

	b = c.Replace(b)

	err = json.Unmarshal(b, &r)
	if err != nil {
		return nil, err
	}

	return httputil.DumpRequest(r.r, true)
}

func (c *RequestCodec) Decode(b []byte) (any, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return nil, err
	}
	a, err := asAny(NewRequest(r))
	if err != nil {
		return nil, err
	}
	return c.Transform(a)
}

func (c *RequestCodec) Kind() string {
	return "http"
}

type ResponseCodec struct {
	BaseCodec
}

func NewResponseCodec() *ResponseCodec {
	return &ResponseCodec{}
}

func (c *ResponseCodec) Encode(v any) ([]byte, error) {
	r, ok := v.(*Response)
	if !ok {
		return nil, fmt.Errorf("ResponseCodec.FormatError: invalid type %T", v)
	}

	b, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}

	b = c.Replace(b)

	err = json.Unmarshal(b, &r)
	if err != nil {
		return nil, err
	}

	b, err = httputil.DumpResponse(r.w, true)
	if err != nil {
		return nil, fmt.Errorf("ResponseCodec.FormatError/httputil.DumpResponse: %w", err)
	}
	return b, nil
}

func (c *ResponseCodec) Decode(b []byte) (any, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}

	a, err := asAny(NewResponse(r))
	if err != nil {
		return nil, err
	}

	return c.Transform(a)
}

func (c *ResponseCodec) Kind() string {
	return "http"
}
