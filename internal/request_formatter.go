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

type RequestFormatter struct {
	js *JsonFormatter
}

func NewRequestFormatter(js *JsonFormatter) *RequestFormatter {
	return &RequestFormatter{
		js: js,
	}
}

func (f *RequestFormatter) Kind() string {
	return "http"
}

type requestData struct {
	Request *Request `json:"request"`
}

func (f *RequestFormatter) Format(v any) ([]byte, error) {
	r, ok := v.(*http.Request)
	if !ok {
		return nil, fmt.Errorf("RequestFormatter.FormatError: %w", errors.ErrUnsupported)
	}
	rr, err := NewRequest(r)
	if err != nil {
		return nil, err
	}

	b, err := f.js.Format(&requestData{rr})
	if err != nil {
		return nil, err
	}

	var d requestData
	if err := cmp.Or(json.Unmarshal(b, &d), d.Request.CopyTo(r)); err != nil {
		return nil, err
	}

	return httputil.DumpRequest(r, true)
}

func (f *RequestFormatter) Parse(b []byte) (any, error) {
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return nil, fmt.Errorf("RequestFormatter.ParseError: %w", err)
	}

	rr, err := NewRequest(r)
	if err != nil {
		return nil, fmt.Errorf("RequestFormatter.ParseError: %w", err)
	}

	rb, err := json.Marshal(&requestData{rr})
	if err != nil {
		return nil, fmt.Errorf("RequestFormatter.ParseError: %w", err)
	}

	return f.js.Parse(rb)
}
