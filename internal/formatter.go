package internal

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

var defaultMask = "[REDACTED]"

type JsonFormatter struct {
	mask       string
	maskFields []string
	maskPaths  []string
	pretty     bool
	masked     map[string]struct{}
}

func NewJsonFormatter() *JsonFormatter {
	return &JsonFormatter{
		pretty: true,
		masked: make(map[string]struct{}),
		mask:   defaultMask,
	}
}

func (f *JsonFormatter) Pretty(pretty bool) *JsonFormatter {
	f.pretty = pretty
	return f
}

func (f *JsonFormatter) Mask(mask string) *JsonFormatter {
	f.mask = mask
	return f
}

func (f *JsonFormatter) MaskPaths(paths ...string) *JsonFormatter {
	f.maskPaths = paths
	return f
}

func (f *JsonFormatter) MaskFields(fields ...string) *JsonFormatter {
	f.maskFields = fields
	return f
}

func (f *JsonFormatter) Kind() string {
	return "json"
}

func (f *JsonFormatter) Format(v any) ([]byte, error) {
	a, err := asAny(v)
	if err != nil {
		return nil, err
	}

	a = Reviver(a, f.maskFunc)

	if f.pretty {
		return json.MarshalIndent(a, "", "  ")
	}

	return json.Marshal(a)
}

func (f *JsonFormatter) Parse(b []byte) (any, error) {
	var a any
	err := json.Unmarshal(b, &a)
	return a, err
}

func (f *JsonFormatter) maskFunc(key string, value any) any {
	if slices.Contains(f.maskPaths, key) {
		f.masked[key] = struct{}{}
		return f.mask
	}

	parts := strings.Split(key, ".")
	field := parts[len(parts)-1]
	if slices.Contains(f.maskFields, field) {
		f.masked[field] = struct{}{}
		return f.mask
	}

	return value
}

func asAny(v any) (a any, err error) {
	switch t := v.(type) {
	case []byte:
		if !json.Valid(t) {
			return t, nil
		}
		err = json.Unmarshal(t, &a)
	case json.RawMessage:
		if !json.Valid(t) {
			return t, nil
		}
		err = json.Unmarshal(t, &a)
	default:
		var b []byte
		b, err = json.Marshal(t)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(b, &a)
	}
	return
}

func (f *JsonFormatter) Err() error {
	var skipped []string
	keys := append(f.maskFields, f.maskPaths...)
	for _, k := range keys {
		if _, ok := f.masked[k]; !ok {
			skipped = append(skipped, k)
		}
	}
	if len(skipped) > 0 {
		return fmt.Errorf("%w: %v", ErrNotFound, skipped)
	}
	return nil
}
