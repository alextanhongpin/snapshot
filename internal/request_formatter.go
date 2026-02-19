package internal

import (
	"bufio"
	"bytes"
	"fmt"
	"net/http"
	"net/http/httputil"
)

type requestData struct {
	Request *EditableRequest `json:"request"`
}

type RequestFormatter struct {
}

func NewRequestFormatter() *RequestFormatter {
	return &RequestFormatter{}
}

func (f *RequestFormatter) Kind() string {
	return "http"
}

func (f *RequestFormatter) Format(v any) ([]byte, error) {
	r, ok := v.(*Request)
	if !ok {
		return nil, fmt.Errorf("RequestFormatter.FormatError: invalid type %T", v)
	}

	return httputil.DumpRequest(r.r, true)
}

func (f *RequestFormatter) Parse(b []byte) (any, error) {
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return nil, fmt.Errorf("RequestFormatter.ParseError: %w", err)
	}

	rr, err := NewEditableRequest(r)
	if err != nil {
		return nil, err
	}

	return asAny(&requestData{rr})
}
