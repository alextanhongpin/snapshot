package internal

import (
	"errors"
)

var ErrNotFound = errors.New("not found")

func Reviver(a any, fn func(key string, value any) any) any {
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
