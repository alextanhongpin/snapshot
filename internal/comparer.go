package internal

import (
	"strings"

	"github.com/google/go-cmp/cmp"
)

var ComparerName = "comparer"

type comparer interface {
	Compare(want, got any) error
}

var _ comparer = (*Comparer)(nil)

type Comparer struct {
	color   bool
	name    string
	notify  func(string, string)
	options cmp.Options
}

func NewComparer() *Comparer {
	return &Comparer{
		name:   ComparerName,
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

func (c *Comparer) Ignore(patterns ...string) *Comparer {
	if len(patterns) == 0 {
		return c
	}

	c.options = append(c.options, c.ignore(patterns))
	return c
}

func (c *Comparer) Compare(want, got any) error {
	diff := cmp.Diff(want, got, c.options...)
	if diff != "" {
		return NewDiffError(diff, c.color)
	}

	return nil
}

func (c *Comparer) ignore(patterns []string) cmp.Option {
	return cmp.FilterPath(func(p cmp.Path) bool {
		paths := normalizePath(p)
		path, _ := paths.Last()
		field := path.String()
		fullPath := paths.String()

		for _, p := range patterns {
			if strings.EqualFold(p, field) || strings.EqualFold(p, fullPath) {
				c.notify(c.name, p)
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
