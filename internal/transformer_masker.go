package internal

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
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

func (m *Masker) Err() error {
	var res []string
	for k, v := range m.masked {
		if v {
			continue
		}
		res = append(res, k)
	}
	if len(res) == 0 {
		return nil
	}
	sort.Strings(res)
	return fmt.Errorf("%w: %s", ErrNotFound, strings.Join(res, ", "))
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
	defer func() {
		if err != nil {
			err = fmt.Errorf("asAnyError: %w", err)
		}
	}()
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
