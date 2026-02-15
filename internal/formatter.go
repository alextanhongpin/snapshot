package internal

import (
	"cmp"
	"encoding/json"
)

var defaultMask = "[REDACTED]"

type JsonFormatterOptions func(*JsonFormatter)

func WithPretty(pretty bool) JsonFormatterOptions {
	return func(f *JsonFormatter) {
		f.Pretty = pretty
	}
}

func WithRemovePaths(paths ...string) JsonFormatterOptions {
	return func(f *JsonFormatter) {
		f.RemovePaths = paths
	}
}

func WithRemoveFields(fields ...string) JsonFormatterOptions {
	return func(f *JsonFormatter) {
		f.RemoveFields = fields
	}
}

func WithMaskPaths(paths ...string) JsonFormatterOptions {
	return func(f *JsonFormatter) {
		f.MaskPaths = paths
	}
}

func WithMaskFields(fields ...string) JsonFormatterOptions {
	return func(f *JsonFormatter) {
		f.MaskFields = fields
	}
}

func WithMask(mask string) JsonFormatterOptions {
	return func(f *JsonFormatter) {
		f.Mask = mask
	}
}

type JsonFormatter struct {
	Mask         string
	MaskFields   []string
	MaskPaths    []string
	Pretty       bool
	RemoveFields []string
	RemovePaths  []string
}

func NewJsonFormatter(opts ...JsonFormatterOptions) *JsonFormatter {
	f := &JsonFormatter{
		Pretty: true,
	}
	return f.Apply(opts...)
}

func (f *JsonFormatter) Apply(opts ...JsonFormatterOptions) *JsonFormatter {
	for _, o := range opts {
		o(f)
	}
	return f
}

func (f *JsonFormatter) Kind() string {
	return "json"
}

func (f *JsonFormatter) Format(v any) ([]byte, error) {
	a, err := f.asAny(v)
	if err != nil {
		return nil, err
	}
	a, err = f.mask(a)
	if err != nil {
		return nil, err
	}
	if f.Pretty {
		return json.MarshalIndent(a, "", " ")
	}

	return json.Marshal(a)
}

func (f *JsonFormatter) Parse(b []byte, v any) error {
	if f.canPrune() {
		var a any
		err := json.Unmarshal(b, &a)
		if err != nil {
			return err
		}
		a, err = f.prune(a)
		if err != nil {
			return err
		}
		b, err = json.Marshal(a)
		if err != nil {
			return err
		}
	}

	return json.Unmarshal(b, &v)
}

func (f *JsonFormatter) asAny(v any) (a any, err error) {
	switch t := v.(type) {
	case []byte:
		err = json.Unmarshal(t, &a)
	case json.RawMessage:
		err = json.Unmarshal(t, &a)
	case map[string]any:
		a = t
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

func (f *JsonFormatter) mask(v any) (any, error) {
	mask := cmp.Or(f.Mask, defaultMask)

	var mappers []interface {
		mapper
		Err() error
	}
	if len(f.MaskFields) > 0 {
		mappers = append(mappers, newFieldMapper(f.MaskFields, mask))
	}
	if len(f.MaskPaths) > 0 {
		mappers = append(mappers, newPathMapper(f.MaskPaths, mask))
	}

	for _, m := range mappers {
		v = Reviver(v, m)
		if err := m.Err(); err != nil {
			return nil, err
		}
	}
	return v, nil
}

func (f *JsonFormatter) canPrune() bool {
	return len(f.RemoveFields)+len(f.RemovePaths) > 0
}

func (f *JsonFormatter) prune(v any) (any, error) {
	var mappers []interface {
		mapper
		Err() error
	}
	if len(f.RemoveFields) > 0 {
		mappers = append(mappers, newFieldMapper(f.RemoveFields, nil))
	}
	if len(f.RemovePaths) > 0 {
		mappers = append(mappers, newPathMapper(f.RemovePaths, nil))
	}

	for _, m := range mappers {
		v = Reviver(v, m)
		if err := m.Err(); err != nil {
			return nil, err
		}
	}
	return v, nil
}
