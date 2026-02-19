package internal

import (
	"errors"
	"strings"
)

var ErrNotFound = errors.New("not found")

type Path struct {
	Value   string
	IsArray bool
}

func (p Path) String() string {
	if p.IsArray {
		return p.Value + "[]"
	}

	return p.Value
}

type Paths []Path

func (sp *Paths) Push(ps ...Path) {
	s := *sp
	s = append(s, ps...)
	*sp = s
}

func (p Paths) Last() (Path, bool) {
	if len(p) == 0 {
		return Path{}, false
	}

	return p[len(p)-1], true
}

func (sp *Paths) Pop() (Path, bool) {
	n := len(*sp)
	if n == 0 {
		return Path{}, false
	}
	s := *sp
	last := s[n-1]
	*sp = s[:n-1]
	return last, true
}

func (paths Paths) String() string {
	res := make([]string, len(paths))
	for i, p := range paths {
		res[i] = p.String()
	}

	return strings.Join(res, ".")
}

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
