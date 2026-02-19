package internal

import "encoding/json"

type parser interface {
	Parse(b []byte) (any, error)
}

var _ parser = (*AnyParser)(nil)

type AnyParser struct {
}

func NewAnyParser() *AnyParser {
	return &AnyParser{}
}

func (p *AnyParser) Parse(b []byte) (any, error) {
	var a any
	err := json.Unmarshal(b, &a)
	return a, err
}
