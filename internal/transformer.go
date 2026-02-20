package internal

import (
	"encoding/json"
	"fmt"
	"strings"
)

type transformer interface {
	Transform(any) error
}

var MaskValue = "[REDACTED]"

var _ transformer = (*Masker)(nil)

type Masker struct {
	value    string
	name     string
	notify   func(string, string)
	patterns []string
}

func NewMasker() *Masker {
	return &Masker{
		value:  MaskValue,
		name:   "masker",
		notify: func(string, string) {},
	}
}

func (m *Masker) MaskValue(value string) *Masker {
	m.value = value
	return m
}

func (m *Masker) On(fn func(string, string)) *Masker {
	m.notify = fn
	return m
}

func (m *Masker) Mask(patterns ...string) *Masker {
	m.patterns = patterns
	return m
}

func (m *Masker) Transform(v any) error {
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

	// Handle lowercase issue with yaml...
	for _, p := range m.patterns {
		if strings.EqualFold(p, path) || strings.EqualFold(p, field) {
			m.notify(m.name, p)
			return m.value
		}
	}

	return value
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
