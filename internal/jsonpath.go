// You can edit this code!
// Click here and start typing.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	data := map[string]any{
		"name": map[string]any{
			"age":     1,
			"hobbies": []any{"1324", "2222"},
		},
	}
	fmt.Println(set(data, "name.hobbies[1]", "333333"))
	fmt.Println(set(data, "age", 12))
	fmt.Println(get(data, "name.hobbies[0]"))
	fmt.Println(get(data, "age"))
	fmt.Println(data)
}

func get(v any, path string) any {
	var ok bool
	for _, p := range parsePath(path) {
		v, ok = getter(v, p)
		if !ok {
			return nil
		}
	}

	return v
}

func set(v any, path string, value any) error {
	paths := parsePath(path)
	var ok bool
	for _, p := range paths[:len(paths)-1] {
		v, ok = getter(v, p)
		if !ok {
			return errors.New("not found")
		}
	}

	last := paths[len(paths)-1]

	return setter(v, last, value)
}

func getter(data any, key any) (any, bool) {
	switch v := key.(type) {
	case string:
		m, ok := data.(map[string]any)
		if !ok {
			return nil, false
		}
		value, ok := m[v]
		return value, ok
	case int:
		s, ok := data.([]any)
		if !ok {
			return nil, false
		}
		if len(s) < v {
			return nil, false
		}

		return s[v], true
	default:
		panic(errors.ErrUnsupported)
	}
}

func setter(data any, key any, value any) error {
	switch v := key.(type) {
	case string:
		m, ok := data.(map[string]any)
		if !ok {
			return errors.New("not a map")
		}
		m[v] = value
	case int:
		s, ok := data.([]any)
		if !ok {
			return errors.New("not a slice")
		}
		s[v] = value
	default:
		return errors.New("unknown")
	}

	return nil
}

func parse(key string) (string, int) {
	i := strings.Index(key, "[")
	j := strings.Index(key, "]")
	if i > -1 && i < j && j == len(key)-1 {
		a := key[:i]
		b := key[i+1 : j]
		n := len(b)
		if n == 0 || n > 1 && key[0] == '0' {
			panic("invalid")
		}
		p, err := strconv.Atoi(b)
		if err != nil {
			panic(err)
		}
		return a, p
	}

	return key, -1
}

func parsePath(path string) []any {
	var paths []any
	for _, p := range strings.Split(path, ".") {
		key, idx := parse(p)
		paths = append(paths, key)
		if idx != -1 {
			paths = append(paths, idx)
		}
	}
	return paths
}
