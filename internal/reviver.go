package internal

import (
	"errors"
	"fmt"
	"strings"
)

var ErrNotFound = errors.New("not found")

type mapper interface {
	Map(key string, value any) any
}

func Reviver(a any, fn mapper) any {
	var walk func(a any, key string) any
	walk = func(a any, key string) any {
		switch t := a.(type) {
		case map[string]any:
			for k, v := range t {
				if key == "" {
					t[k] = walk(v, k)
				} else {
					t[k] = walk(v, key+"."+k)
				}
			}
			return t
		case []any:
			for i, p := range t {
				if key == "" {
					t[i] = walk(p, "[]")
				} else {
					t[i] = walk(p, key+"[]")
				}
			}
			return t
		default:
			return fn.Map(key, t)
		}
	}

	return walk(a, "")
}

type pathMapper struct {
	paths map[string]bool
	value any
}

func newPathMapper(paths []string, value any) *pathMapper {
	m := make(map[string]bool)
	for _, path := range paths {
		m[path] = false
	}

	return &pathMapper{
		paths: m,
		value: value,
	}
}

func (m *pathMapper) Map(key string, value any) any {
	if _, ok := m.paths[key]; ok {
		m.paths[key] = true
		return m.value
	}

	return value
}

func (m *pathMapper) Err() error {
	var keys []string
	for k, v := range m.paths {
		if v {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return nil
	}

	return fmt.Errorf("%w: %s", ErrNotFound, strings.Join(keys, ", "))
}

type fieldMapper struct {
	fields map[string]bool
	value  any
}

func newFieldMapper(fields []string, value any) *fieldMapper {
	m := make(map[string]bool)
	for _, f := range fields {
		m[f] = false
	}

	return &fieldMapper{
		fields: m,
		value:  value,
	}
}

func (m *fieldMapper) Map(key string, value any) any {
	parts := strings.Split(key, ".")
	field := parts[len(parts)-1]
	if _, ok := m.fields[field]; ok {
		m.fields[field] = true
		return m.value
	}

	return value
}

func (m *fieldMapper) Err() error {
	var keys []string
	for k, v := range m.fields {
		if v {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return nil
	}

	return fmt.Errorf("%w: %s", ErrNotFound, strings.Join(keys, ", "))
}
