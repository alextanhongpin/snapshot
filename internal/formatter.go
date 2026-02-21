package internal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httputil"

	"go.yaml.in/yaml/v4"
)

type formatter interface {
	Format(v any, kind string) ([]byte, error)
}

var _ formatter = (*Formatter)(nil)

type Formatter struct {
	formatters []formatter
}

func NewFormatter() *Formatter {
	return &Formatter{
		formatters: []formatter{
			new(JsonFormatter),
			new(RequestFormatter),
			new(ResponseFormatter),
			new(YamlFormatter),
		},
	}
}

func (f *Formatter) Add(formatters ...formatter) *Formatter {
	f.formatters = append(f.formatters, formatters...)
	return f
}

func (f *Formatter) Set(formatters ...formatter) *Formatter {
	f.formatters = formatters
	return f
}

func (f *Formatter) Format(v any, kind string) ([]byte, error) {
	for _, formatter := range f.formatters {
		b, err := formatter.Format(v, kind)
		if errors.Is(err, errors.ErrUnsupported) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("Formatter.FormatError: kind=%s cause=%w", kind, err)
		}
		return b, nil
	}

	return nil, fmt.Errorf("Formatter.FormatError: kind=%s cause=%w", kind, errors.ErrUnsupported)
}

type YamlFormatter struct{}

func (f *YamlFormatter) Format(v any, kind string) ([]byte, error) {
	if kind != KindYAML {
		return nil, errors.ErrUnsupported
	}
	return yaml.Marshal(v)
}

type JsonFormatter struct{}

func (f *JsonFormatter) Format(v any, kind string) ([]byte, error) {
	if kind != KindJSON {
		return nil, errors.ErrUnsupported
	}
	return json.MarshalIndent(v, "", "  ")
}

type RequestFormatter struct{}

func (f *RequestFormatter) Format(v any, kind string) ([]byte, error) {
	if kind != KindRequestHTTP {
		return nil, errors.ErrUnsupported
	}
	r, ok := v.(*Request)
	if !ok {
		return nil, fmt.Errorf("RequestFormatter.FormatError: invalid type %T", v)
	}

	return httputil.DumpRequest(r.r, true)
}

type ResponseFormatter struct{}

func (f *ResponseFormatter) Format(v any, kind string) ([]byte, error) {
	if kind != KindResponseHTTP {
		return nil, errors.ErrUnsupported
	}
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
