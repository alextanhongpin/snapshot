package internal

import (
	"bytes"
	"encoding/json"
)

type JsonFormatter struct {
	pretty bool
}

func NewJsonFormatter() *JsonFormatter {
	return &JsonFormatter{
		pretty: true,
	}
}

func (f *JsonFormatter) Pretty(pretty bool) *JsonFormatter {
	f.pretty = pretty
	return f
}

func (f *JsonFormatter) Kind() string {
	return "json"
}

func (f *JsonFormatter) Format(v any) ([]byte, error) {
	if f.pretty {
		return json.MarshalIndent(v, "", "  ")
	}

	return json.Marshal(v)
}

func (f *JsonFormatter) Parse(b []byte) (any, error) {
	var a any
	err := json.Unmarshal(b, &a)
	return a, err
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
