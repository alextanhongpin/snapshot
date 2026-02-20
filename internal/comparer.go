package internal

import (
	"strings"

	"github.com/google/go-cmp/cmp"
)

type Comparer struct {
	color   bool
	name    string
	notify  func(string, string)
	options cmp.Options
}

func NewComparer() *Comparer {
	return &Comparer{
		name:   "comparer",
		notify: func(string, string) {},
	}
}

func (c *Comparer) WithOptions(options ...cmp.Option) *Comparer {
	c.options = append(c.options, options...)
	return c
}

func (c *Comparer) Color(color bool) *Comparer {
	c.color = color
	return c
}

func (c *Comparer) On(fn func(string, string)) *Comparer {
	c.notify = fn
	return c
}

func (c *Comparer) IgnoreFields(fields ...string) *Comparer {
	if len(fields) == 0 {
		return c
	}
	c.options = append(c.options, c.ignoreFields(fields))
	return c
}

func (c *Comparer) IgnorePaths(paths ...string) *Comparer {
	if len(paths) == 0 {
		return c
	}
	c.options = append(c.options, c.ignorePaths(paths))
	return c
}

func (c *Comparer) Compare(want, got any) error {
	diff := cmp.Diff(want, got, c.options...)
	if diff != "" {
		return NewDiffError(diff, c.color)
	}

	return nil
}

func (c *Comparer) ignorePaths(paths []string) cmp.Option {
	return cmp.FilterPath(func(p cmp.Path) bool {
		path := normalizePath(p).String()

		for _, p := range paths {
			if strings.EqualFold(p, path) {
				c.notify(c.name, p)
				return true
			}
		}

		return false
	}, cmp.Ignore())
}

func (c *Comparer) ignoreFields(fields []string) cmp.Option {
	return cmp.FilterPath(func(p cmp.Path) bool {

		paths := normalizePath(p)
		path, _ := paths.Last()
		field := path.String()

		for _, f := range fields {
			if strings.EqualFold(f, field) {
				c.notify(c.name, f)
				return true
			}
		}

		return false
	}, cmp.Ignore())
}

func normalizePath(p cmp.Path) Paths {
	var paths Paths
	for i := 1; i < len(p); i += 2 {
		s := p[i].String()
		s = strings.TrimPrefix(s, `["`)
		s = strings.TrimSuffix(s, `"]`)
		if s[0] == '[' {
			p, ok := paths.Pop()
			if !ok {
				panic("normalizePathError/paths.Pop()")
			}
			p.IsArray = true
			paths.Push(p)
		} else {
			paths.Push(Path{Value: s})
		}
	}
	return paths
}
