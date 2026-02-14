package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found")

func main() {
	data := map[string]any{
		"name": map[string]any{
			"age":     1,
			"hobbies": []any{"1324", "2222"},
			"meta": []any{
				map[string]any{
					"foo": "bar",
					"bar": "foo",
				},
				map[string]any{
					"foo": "baz",
				},
			},
		},
	}
	fmt.Println(reviver(data, func(key string, value any) any {
		if key == "name.hobbies[]" {
			return "edited"
		}
		fmt.Println(key, value)
		return value
	}))
	fmt.Println(data)
}

func reviver(a any, fn func(key string, value any) any) any {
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
			return fn(key, t)
		}
	}

	return walk(a, "")
}
