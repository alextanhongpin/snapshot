package internal

import (
	"encoding/json"
	"fmt"
	"slices"
)

var defaultMask = "[REDACTED]"

var _ transformer = (*Masker)(nil)

type Masker struct {
	fields []string
	mask   string
	masked map[string]bool
	paths  []string
}

func NewMasker() *Masker {
	return &Masker{
		mask: defaultMask,
	}
}

func (m *Masker) Masked(masked map[string]bool) *Masker {
	m.masked = masked
	return m
}

func (m *Masker) Mask(mask string) *Masker {
	m.mask = mask
	return m
}

func (m *Masker) Paths(paths ...string) *Masker {
	m.paths = paths
	return m
}

func (m *Masker) Fields(fields ...string) *Masker {
	m.fields = fields
	return m
}

func (m *Masker) Transform(v any) error {
	m.add(m.paths...)
	m.add(m.fields...)

	a, err := asAny(v)
	if err != nil {
		return fmt.Errorf("Masker.TransformError/asAny: %w", err)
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

	// Should we lowercase/strings.EqualFold here to cater for yaml?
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
		if _, ok := m.masked[f]; !ok {
			m.masked[f] = false
		}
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
