package internal

import (
	"fmt"
	"strings"

	"github.com/google/go-cmp/cmp"
)

type Comparer struct {
	color   bool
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

func (c *Comparer) IgnoreFields(fields ...string) *Comparer {
	if len(fields) == 0 {
		return c
	}
	c.Options = append(c.Options, IgnoreFields(fields))
	return c
}

func (c *Comparer) IgnorePaths(paths ...string) *Comparer {
	if len(paths) == 0 {
		return c
	}
	c.Options = append(c.Options, IgnorePaths(paths))
	return c
}

func (c *Comparer) Compare(want, got any) error {
	diff := cmp.Diff(want, got, c.Options...)
	if diff != "" {
		return NewDiffError(diff, c.color)
	}

	return nil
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
