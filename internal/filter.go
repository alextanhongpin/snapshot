package internal

import (
	"regexp"
)

type Filter struct {
	replace []*regexp.Regexp
	with    []string
}

func NewFilter(m map[string]string) *Filter {
	replace := make([]*regexp.Regexp, 0, len(m))
	with := make([]string, 0, len(m))
	for k, v := range m {
		replace = append(replace, regexp.MustCompile(k))
		with = append(with, v)
	}

	return &Filter{
		replace: replace,
		with:    with,
	}
}

func (f *Filter) Filter(b []byte) []byte {
	for i, r := range f.replace {
		b = r.ReplaceAll(b, []byte(f.with[i]))
	}
	return b
}
