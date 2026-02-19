package internal

import "go.yaml.in/yaml/v4"

var _ formatter = (*YamlFormatter)(nil)

type YamlFormatter struct {
}

func NewYamlFormatter() *YamlFormatter {
	return &YamlFormatter{}
}

func (f *YamlFormatter) Format(v any) (b []byte, kind string, err error) {
	if t, ok := v.(formattable); ok {
		return t.Format()
	}

	b, err = yaml.Marshal(v)
	if err != nil {
		return
	}

	kind = "yaml"
	return
}
