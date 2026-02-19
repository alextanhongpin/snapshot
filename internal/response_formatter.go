package internal

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httputil"
)

type responseData struct {
	Response *EditableResponse `json:"response"`
}

type ResponseFormatter struct {
}

func NewResponseFormatter() *ResponseFormatter {
	return &ResponseFormatter{}
}

func (f *ResponseFormatter) Kind() string {
	return "http"
}

func (f *ResponseFormatter) Format(v any) ([]byte, error) {
	r, ok := v.(*Response)
	if !ok {
		return nil, fmt.Errorf("ResponseFormatter.FormatError: %w", errors.ErrUnsupported)
	}
	return httputil.DumpResponse(r.w, true)
}

func (f *ResponseFormatter) Parse(b []byte) (any, error) {
	w, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}

	resp, err := NewEditableResponse(w)
	if err != nil {
		return nil, err
	}

	return asAny(&responseData{resp})
}
