package internal

import (
	"cmp"
	"encoding/json"
	"slices"
)

var defaultMask = "[REDACTED]"

type Masker struct {
	fields []string
	mask   string
	masked map[string]bool
	paths  []string
}

func NewMasker() *Masker {
	return &Masker{
		mask:   defaultMask,
		masked: make(map[string]bool),
	}
}

func (m *Masker) Mask(mask string) *Masker {
	m.mask = mask
	return m
}

func (m *Masker) Paths(paths ...string) *Masker {
	m.paths = paths
	m.add(paths...)
	return m
}

func (m *Masker) Fields(fields ...string) *Masker {
	m.fields = fields
	m.add(fields...)
	return m
}

type updatable interface {
	Update(func(any) error) error
}

func (m *Masker) Transform(v any) error {
	if e, ok := v.(updatable); ok {
		return e.Update(m.transform)
	}

	return m.transform(v)
}

func (m *Masker) transform(v any) error {
	a, err := asAny(v)
	if err != nil {
		return err
	}
	a = Reviver(a, m.reviverFunc)
	b, err := json.Marshal(a)
	if err != nil {
		return err
	}

	return json.Unmarshal(b, &v)
}

func (m *Masker) reviverFunc(paths Paths, value any) any {
	path := paths.String()
	last, _ := paths.Last()
	field := last.String()

	if slices.Contains(m.paths, path) {
		m.masked[path] = true
		return m.mask
	}
	if slices.Contains(m.fields, field) {
		m.masked[field] = true
		return m.mask
	}

	return value
}

func (m *Masker) add(fields ...string) {
	for _, f := range fields {
		m.masked[f] = cmp.Or(m.masked[f], false)
	}
}

func asAny(v any) (a any, err error) {
	switch m := v.(type) {
	case []byte:
		if !json.Valid(m) {
			return m, nil
		}
		err = json.Unmarshal(m, &a)
	case json.RawMessage:
		if !json.Valid(m) {
			return m, nil
		}
		err = json.Unmarshal(m, &a)
	default:
		var b []byte
		b, err = json.Marshal(m)
		if err != nil {
			return nil, err
		}

		err = json.Unmarshal(b, &a)
	}
	return
}
