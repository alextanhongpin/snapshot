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
	paths := strings.Split(path, ".")
	node := v
	for _, p := range paths {
		key, idx := parse(p)
		n, ok := getter(node, key)
		if !ok {
			return nil
		}
		if idx > -1 {
			n, ok = getter(n, idx)
			if !ok {
				return nil
			}
		}
		node = n
	}
	return node
}

func set(v any, path string, value any) error {
	paths := strings.Split(path, ".")
	for _, path := range paths[:len(paths)-1] {
		v = get(v, path)
	}

	last := paths[len(paths)-1]
	key, idx := parse(last)
	if idx < 0 {
		return setter(v, last, value)
	}
	v = get(v, key)
	return setter(v, idx, value)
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
