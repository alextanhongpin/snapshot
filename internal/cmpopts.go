package internal

import (
	"slices"
	"strings"

	"github.com/google/go-cmp/cmp"
)

func IgnorePaths(paths []string) cmp.Option {
	return cmp.FilterPath(func(p cmp.Path) bool {
		path := normalizePath(p)

		return slices.Contains(paths, path)
	}, cmp.Ignore())
}

func IgnoreFields(fields []string) cmp.Option {
	return cmp.FilterPath(func(p cmp.Path) bool {
		path := normalizePath(p)
		parts := strings.Split(path, ".")
		field := parts[len(parts)-1]

		return slices.Contains(fields, field)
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
