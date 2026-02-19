package internal

import (
	"bytes"
	"encoding/json"
)

var _ formatter = (*JsonFormatter)(nil)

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

func (f *JsonFormatter) Format(v any) (b []byte, kind string, err error) {
	if t, ok := v.(formattable); ok {
		return t.Format()
	}

	if f.pretty {
		b, err = json.MarshalIndent(v, "", "  ")
	} else {
		b, err = json.Marshal(v)
	}
	if err != nil {
		return
	}

	kind = "json"
	return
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
