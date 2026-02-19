package internal

import (
	"fmt"
	"strings"

	"github.com/google/go-cmp/cmp"
)

type Comparer struct {
	color   bool
	ignored map[string]bool
	Options cmp.Options
}

func NewComparer() *Comparer {
	return new(Comparer)
}

func (c *Comparer) WithOptions(options ...cmp.Option) *Comparer {
	c.Options = append(c.Options, options...)
	return c
}

func (c *Comparer) Color(color bool) *Comparer {
	c.color = color
	return c
}

// NOTE: This must be called before IgnoreFields or IgnorePaths, otherwise it will error.
func (c *Comparer) Ignored(ignored map[string]bool) *Comparer {
	c.ignored = ignored
	return c
}

func (c *Comparer) IgnoreFields(fields ...string) *Comparer {
	if len(fields) == 0 {
		return c
	}
	c.Options = append(c.Options, c.ignoreFields(fields))
	return c
}

func (c *Comparer) IgnorePaths(paths ...string) *Comparer {
	if len(paths) == 0 {
		return c
	}
	c.Options = append(c.Options, c.ignorePaths(paths))
	return c
}

func (c *Comparer) Compare(want, got any) error {
	diff := cmp.Diff(want, got, c.Options...)
	if diff != "" {
		return NewDiffError(diff, c.color)
	}

	return nil
}

func (c *Comparer) add(paths ...string) {
	for _, p := range paths {
		if _, ok := c.ignored[p]; !ok {
			c.ignored[p] = false
		}
	}
}

func (c *Comparer) ignorePaths(paths []string) cmp.Option {
	return cmp.FilterPath(func(p cmp.Path) bool {
		c.add(paths...)

		path := normalizePath(p)

		for _, p := range paths {
			if strings.EqualFold(p, path) {
				c.ignored[p] = true
				return true
			}
		}

		return false
	}, cmp.Ignore())
}

func (c *Comparer) ignoreFields(fields []string) cmp.Option {
	return cmp.FilterPath(func(p cmp.Path) bool {
		c.add(fields...)

		path := normalizePath(p)
		parts := strings.Split(path, ".")
		field := parts[len(parts)-1]

		for _, f := range fields {
			if strings.EqualFold(f, field) {
				c.ignored[f] = true
				return true
			}
		}

		return false
	}, cmp.Ignore())
}

func normalizePath(p cmp.Path) string {
	var runes []rune
	for i := 1; i < len(p); i += 2 {
		s := p[i].String()
		s = strings.TrimPrefix(s, `["`)
		s = strings.TrimSuffix(s, `"]`)
		if s[0] == '[' {
			runes = runes[:len(runes)-1]
			runes = append(runes, '[', ']')
		} else {
			runes = append(runes, []rune(s)...)
		}
		runes = append(runes, '.')
	}
	if len(runes) > 0 {
		runes = runes[:len(runes)-1]
	}
	return string(runes)
}

type DiffError struct {
	Message string
}

func (e *DiffError) Error() string {
	return e.Message
}

func NewDiffError(diff string, color bool) error {
	if !color {
		return &DiffError{Message: fmt.Sprintf("-want/+got\n%s", diff)}
	}

	lines := strings.Split(diff, "\n")
	for i, line := range lines {
		switch {
		case strings.HasPrefix(line, "-"):
			lines[i] = red(line)
		case strings.HasPrefix(line, "+"):
			lines[i] = green(line)
		}
	}

	header := []string{
		red("-want") + "/" + green("+got"),
	}
	lines = append(header, lines...)
	return &DiffError{Message: strings.Join(lines, "\n")}
}

func escapeCode(code int) string {
	return fmt.Sprintf("\x1b[%dm", code)
}

func color(code int, s string) string {
	return fmt.Sprintf("%s%s%s", escapeCode(code), s, escapeCode(0))
}

func red(s string) string {
	return color(31, s)
}

func green(s string) string {
	return color(32, s)
}
