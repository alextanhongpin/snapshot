// You can edit this code!
// Click here and start typing.
package main

import (
	"errors"
	"fmt"
	"regexp"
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

var re = regexp.MustCompile(`(\w+)(\[(\d+)\])?`)

func get(v any, path string) any {
	paths := strings.Split(path, ".")
	node := v
	for _, p := range paths {
		matches := re.FindStringSubmatch(p)
		f := matches[1]
		i := matches[3]

		n, ok := getter(node, f)
		if !ok {
			return nil
		}
		if i != "" {
			p, err := strconv.Atoi(i)
			if err != nil {
				return nil
			}
			n, ok = getter(n, p)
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
	matches := re.FindStringSubmatch(last)
	key := matches[1]
	idx := matches[3]
	if idx == "" {
		return setter(v, last, value)
	}
	v = get(v, key)
	i, err := strconv.Atoi(idx)
	if err != nil {
		return err
	}

	return setter(v, i, value)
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
