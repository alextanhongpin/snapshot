package internal

func Reviver(a any, fn func(paths Paths, value any) any) any {
	var walk func(paths Paths, a any) any
	walk = func(paths Paths, a any) any {
		switch t := a.(type) {
		case map[string]any:
			for k, v := range t {
				t[k] = walk(append(paths, Path{Value: k}), v)
			}
			return t
		case []any:
			last, ok := paths.Pop()
			if ok {
				last.IsArray = true
				paths.Push(last)
			}

			for i, p := range t {
				t[i] = walk(paths, p)
			}
			return t
		default:
			return fn(paths, t)
		}
	}

	return walk(nil, a)
}
