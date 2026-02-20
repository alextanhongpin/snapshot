package internal

import "strings"

type Path struct {
	Value   string
	IsArray bool
}

func (p Path) String() string {
	if p.IsArray {
		return p.Value + "[]"
	}

	return p.Value
}

type Paths []Path

func (sp *Paths) Push(ps ...Path) {
	s := *sp
	s = append(s, ps...)
	*sp = s
}

func (p Paths) Last() (Path, bool) {
	if len(p) == 0 {
		return Path{}, false
	}

	return p[len(p)-1], true
}

func (sp *Paths) Pop() (Path, bool) {
	n := len(*sp)
	if n == 0 {
		return Path{}, false
	}
	s := *sp
	last := s[n-1]
	*sp = s[:n-1]
	return last, true
}

func (paths Paths) String() string {
	res := make([]string, len(paths))
	for i, p := range paths {
		res[i] = p.String()
	}

	return strings.Join(append([]string{"$"}, res...), ".")
}
