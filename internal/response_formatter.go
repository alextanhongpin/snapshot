package internal

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httputil"
)

type ResponseFormatter struct {
	js *JsonFormatter
}

func NewResponseFormatter(js *JsonFormatter) *ResponseFormatter {
	return &ResponseFormatter{
		js: js,
	}
}

func (f *ResponseFormatter) Kind() string {
	return "http"
}

type responseData struct {
	Response *Response `json:"response"`
}

func (f *ResponseFormatter) Format(v any) ([]byte, error) {
	r, ok := v.(*http.Response)
	if !ok {
		return nil, fmt.Errorf("ResponseFormatter.FormatError: %w", errors.ErrUnsupported)
	}
	rr, err := NewResponse(r)
	if err != nil {
		return nil, err
	}
	b, err := f.js.Format(&responseData{rr})
	if err != nil {
		return nil, err
	}
	var d responseData
	if err := cmp.Or(json.Unmarshal(b, &d), d.Response.CopyTo(r)); err != nil {
		return nil, err
	}

	return httputil.DumpResponse(r, true)
}

func (f *ResponseFormatter) Parse(b []byte) (any, error) {
	r, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}

	rr, err := NewResponse(r)
	if err != nil {
		return nil, err
	}

	rb, err := json.Marshal(&responseData{rr})
	if err != nil {
		return nil, err
	}

	return f.js.Parse(rb)
}

func indentJSON(b []byte) ([]byte, error) {
	if !json.Valid(b) {
		return b, nil
	}

	var bb bytes.Buffer
	err := json.Indent(&bb, b, "", "  ")
	if err != nil {
		return nil, err
	}

	return bb.Bytes(), nil
}
