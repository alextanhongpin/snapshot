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
	_ Codec[*Request]  = (*RequestCodec)(nil)
	_ Codec[*Response] = (*ResponseCodec)(nil)
)

type RequestCodec struct {
	BaseCodec
}

func NewRequestCodec() *RequestCodec {
	return &RequestCodec{}
}

func (c *RequestCodec) Encode(r *Request) ([]byte, error) {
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

func (c *RequestCodec) Decode(b []byte) (*Request, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return nil, err
	}
	return NewRequest(r), nil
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

func (c *ResponseCodec) Encode(r *Response) ([]byte, error) {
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

func (c *ResponseCodec) Decode(b []byte) (*Response, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}

	return NewResponse(r), nil
}

func (c *ResponseCodec) Kind() string {
	return "http"
}
