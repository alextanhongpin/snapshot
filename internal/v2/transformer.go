package v2

import (
	"strings"
)

type Transformers []Transformer

func (ts Transformers) Transform(v any) (any, error) {
	var err error
	for _, t := range ts {
		v, err = t.Transform(v)
		if err != nil {
			return nil, err
		}
	}
	return v, nil

}

var _ Transformer = (Ignore)(nil)

type Ignore []string

func (is Ignore) Transform(v any) (any, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return v, nil
	}
	DeletePaths(m, is...)
	return v, nil
}

func ReplacePaths(m map[string]any, value any, paths ...string) {
	var keys []string
	for _, path := range paths {
		after, ok := strings.CutPrefix(path, "$.")
		if ok {
			replacePathValue(m, value, strings.Split(after, "."))
		} else {
			keys = append(keys, after)
		}
	}
	replaceValue(m, value, keys)
}

func replaceValue(a any, value any, keys []string) {
	switch t := a.(type) {
	case map[string]any:
		for _, key := range keys {
			if _, ok := t[key]; ok {
				t[key] = value
			}
		}
		for _, v := range t {
			replaceValue(v, value, keys)
		}
	case []any:
		for _, v := range t {
			replaceValue(v, value, keys)
		}
	}
}

func replacePathValue(a any, value any, keys []string) {
	if len(keys) == 0 {
		return
	}
	switch t := a.(type) {
	case map[string]any:
		if len(keys) == 1 {
			key := keys[0]
			_, ok := t[key]
			if ok {
				t[key] = value
			}
		} else {
			replacePathValue(t[keys[0]], value, keys[1:])
		}
	case []any:
		for _, v := range t {
			replacePathValue(v, value, keys)
		}
	}
}

func DeletePaths(m map[string]any, paths ...string) {
	var keys []string
	for _, path := range paths {
		after, ok := strings.CutPrefix(path, "$.")
		if ok {
			deletePath(m, strings.Split(after, "."))
		} else {
			keys = append(keys, after)
		}
	}
	deleteKeys(m, keys)
}

func deleteKeys(a any, keys []string) {
	switch t := a.(type) {
	case map[string]any:
		for _, key := range keys {
			delete(t, key)
		}
		for _, v := range t {
			deleteKeys(v, keys)
		}
	case []any:
		for _, v := range t {
			deleteKeys(v, keys)
		}
	}
}

func deletePath(a any, keys []string) {
	if len(keys) == 0 {
		return
	}
	switch t := a.(type) {
	case map[string]any:
		if len(keys) == 1 {
			delete(t, keys[0])
		} else {
			deletePath(t[keys[0]], keys[1:])
		}
	case []any:
		for _, v := range t {
			deletePath(v, keys)
		}
	}
}
