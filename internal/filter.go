package internal

import "regexp"

type Filter struct {
	re *regexp.Regexp
	to string
}

func (f *Filter) Filter(b []byte) []byte {
	return f.re.ReplaceAll(b, []byte(f.to))
}

type MultiFilter struct {
	filters []*Filter
}

func NewMultiFilter(m map[string]string) *MultiFilter {
	var filters []*Filter
	for k, v := range m {
		filters = append(filters, &Filter{
			re: regexp.MustCompile(k),
			to: v,
		})
	}
	return &MultiFilter{filters: filters}
}

func (f *MultiFilter) Filter(b []byte) []byte {
	for _, f := range f.filters {
		b = f.Filter(b)
	}

	return b
}
