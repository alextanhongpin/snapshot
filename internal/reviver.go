package internal

func Reviver(a any, fn func(paths Paths, value any) any) any {
	var walk func(a any, paths Paths) any
	walk = func(a any, paths Paths) any {
		switch t := a.(type) {
		case map[string]any:
			for k, v := range t {
				t[k] = walk(v, append(paths, Path{Value: k}))
			}
			return t
		case []any:
			last, ok := paths.Pop()
			if ok {
				last.IsArray = true
				paths.Push(last)
			}

			for i, p := range t {
				t[i] = walk(p, paths)
			}
			return t
		default:
			return fn(paths, t)
		}
	}

	return walk(a, nil)
}
