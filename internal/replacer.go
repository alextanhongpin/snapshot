package internal

import (
	"regexp"
)

type RegexpReplacer struct {
	pattern     *regexp.Regexp
	replacement string
}

func NewRegexpReplacer(pattern, replacement string) *RegexpReplacer {
	return &RegexpReplacer{
		pattern:     regexp.MustCompile(pattern),
		replacement: replacement,
	}
}

func (r *RegexpReplacer) Replace(b []byte) []byte {
	return r.pattern.ReplaceAll(b, []byte(r.replacement))
}

type Replacers []Replacer

func (rs Replacers) Replace(b []byte) []byte {
	for _, r := range rs {
		b = r.Replace(b)
	}
	return b
}
