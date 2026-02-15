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
	a = f.mask(a)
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
		a = f.prune(a)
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

func (f *JsonFormatter) mask(v any) any {
	mask := cmp.Or(f.Mask, defaultMask)

	var fns []ReviverFunc
	if len(f.MaskFields) > 0 {
		fns = append(fns, FieldFunc(f.MaskFields, mask))
	}
	if len(f.MaskPaths) > 0 {
		fns = append(fns, PathFunc(f.MaskPaths, mask))
	}
	if len(fns) == 0 {
		return v
	}

	return Reviver(v, JoinReviverFunc(fns...))
}

func (f *JsonFormatter) canPrune() bool {
	return len(f.RemoveFields)+len(f.RemovePaths) > 0
}

func (f *JsonFormatter) prune(v any) any {
	var fns []ReviverFunc
	if len(f.RemoveFields) > 0 {
		fns = append(fns, FieldFunc(f.RemoveFields, nil))
	}
	if len(f.RemovePaths) > 0 {
		fns = append(fns, PathFunc(f.RemovePaths, nil))
	}
	if len(fns) == 0 {
		return v
	}

	return Reviver(v, JoinReviverFunc(fns...))
}
