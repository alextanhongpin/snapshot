package internal

import (
	"slices"
	"strings"
)

func FieldFunc(fields []string, returnValue any) ReviverFunc {
	return func(key string, value any) any {
		parts := strings.Split(key, ".")
		field := parts[len(parts)-1]
		if slices.Contains(fields, field) {
			return returnValue
		}

		return value
	}
}

func PathFunc(paths []string, returnValue any) ReviverFunc {
	return func(key string, value any) any {
		if slices.Contains(paths, key) {
			return returnValue
		}

		return value
	}
}

type ReviverFunc func(string, any) any

func JoinReviverFunc(fns ...ReviverFunc) ReviverFunc {
	return func(key string, value any) any {
		for _, fn := range fns {
			value = fn(key, value)
			if value == nil {
				return value
			}
		}

		return value
	}
}

func Reviver(a any, fn ReviverFunc) any {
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
