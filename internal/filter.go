package internal

import (
	"regexp"
)

type filter interface {
	Filter([]byte) []byte
}

var _ filter = (*Filter)(nil)

type Filter struct {
	patterns     []*regexp.Regexp
	replacements []string
}

func NewFilter() *Filter {
	return &Filter{}
}

func (f *Filter) Add(pattern, replacement string) *Filter {
	f.patterns = append(f.patterns, regexp.MustCompile(pattern))
	f.replacements = append(f.replacements, replacement)
	return f
}

func (f *Filter) Filter(b []byte) []byte {
	for i, r := range f.patterns {
		b = r.ReplaceAll(b, []byte(f.replacements[i]))
	}

	return b
}
