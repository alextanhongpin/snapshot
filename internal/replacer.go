package internal

import (
	"encoding/json"
	"regexp"
	"slices"

	"github.com/alextanhongpin/core/types/jsonb"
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

type Mask []string

func (ms Mask) Replace(b []byte) []byte {
	if !json.Valid(b) {
		return b
	}
	var a map[string]any
	err := json.Unmarshal(b, &a)
	if err != nil {
		return b
	}
	fields, paths := fieldsOrPaths(ms)
	err = jsonb.Reviver(a, func(key jsonb.Path, value any) (any, error) {
		b, _ := key.Base()
		if slices.Contains(fields, b) || slices.Contains(paths, key.String()) {
			return "[REDACTED]", nil
		}
		return value, nil
	})
	if err != nil {
		panic(err)
	}
	b, err = json.MarshalIndent(a, "", "  ")
	if err != nil {
		panic(err)
	}
	return b
}
