package internal

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
	"strings"

	"go.yaml.in/yaml/v4"
)

type encoder interface {
	// Kind represents the file extension of the encoded type.
	Kind() string

	// Encode encodes the type to bytes.
	Encode(any) ([]byte, error)

	// Decode always returns 'any' type for comparison using cmp.Diff library.
	// It does not return the initial type.
	Decode([]byte) (any, error)
}

var (
	_ encoder = (*JSONEncoder)(nil)
	_ encoder = (*RequestEncoder)(nil)
	_ encoder = (*ResponseEncoder)(nil)
	_ encoder = (*YAMLEncoder)(nil)
)

type TextEncoder struct {
}

func (e *TextEncoder) Encode(v any) ([]byte, error) {
	return fmt.Append(nil, v), nil
}

func (e *TextEncoder) Decode(b []byte) (any, error) {
	return string(bytes.TrimSpace(b)), nil
}

func (e *TextEncoder) Kind() string {
	return "txt"
}

type JSONEncoder struct {
}

func (e *JSONEncoder) Encode(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

func (e *JSONEncoder) Decode(b []byte) (any, error) {
	var a any
	err := json.Unmarshal(b, &a)
	return a, err
}

func (e *JSONEncoder) Kind() string {
	return "json"
}

type YAMLEncoder struct {
}

func (e *YAMLEncoder) Encode(v any) ([]byte, error) {
	return yaml.Marshal(v)
}

func (e *YAMLEncoder) Decode(b []byte) (any, error) {
	var a any
	err := yaml.Unmarshal(b, &a)
	return a, err
}

func (e *YAMLEncoder) Kind() string {
	return "yaml"
}

type RequestEncoder struct {
}

func (e *RequestEncoder) Encode(v any) ([]byte, error) {
	r, ok := v.(*Request)
	if !ok {
		return nil, fmt.Errorf("RequestFormatter.FormatError: invalid type %T", v)
	}

	return httputil.DumpRequest(r.r, true)
}
func (e *RequestEncoder) Kind() string {
	return "http"
}

func (e *RequestEncoder) Decode(b []byte) (any, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return nil, err
	}
	// Exclude content-length since the value could be dynamic.
	r.Header.Del("Content-Length")
	return asAny(NewRequest(r))
}

type ResponseEncoder struct {
}

func (e *ResponseEncoder) Encode(v any) ([]byte, error) {
	r, ok := v.(*Response)
	if !ok {
		return nil, fmt.Errorf("ResponseFormatter.FormatError: invalid type %T", v)
	}

	b, err := httputil.DumpResponse(r.w, true)
	if err != nil {
		return nil, fmt.Errorf("ResponseFormatter.FormatError/httputil.DumpResponse: %w", err)
	}
	return b, nil
}

func (e *ResponseEncoder) Decode(b []byte) (any, error) {
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}
	return asAny(NewResponse(r))
}

func (e *ResponseEncoder) Kind() string {
	return "http"
}

type StructEncoder struct {
}

func (e *StructEncoder) Encode(v any) ([]byte, error) {
	return []byte(strings.TrimSpace(SDump(v))), nil
}

func (e *StructEncoder) Decode(b []byte) (any, error) {
	return string(bytes.TrimSpace(b)), nil
}

func (e *StructEncoder) Kind() string {
	return "struct"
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
