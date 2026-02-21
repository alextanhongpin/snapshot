package internal

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrOutOfOrder = errors.New("snapshot: out of order")
	ErrNotFound   = errors.New("snapshot: not found")
)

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
