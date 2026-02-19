package internal

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"go.yaml.in/yaml/v4"
)

type parser interface {
	Parse(kind string, b []byte) (any, error)
}

var _ parser = (*AnyParser)(nil)

type AnyParser struct {
}

func NewAnyParser() *AnyParser {
	return &AnyParser{}
}

func (p *AnyParser) Parse(kind string, b []byte) (a any, err error) {
	switch kind {
	case "request.http":
		r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
		if err != nil {
			return nil, err
		}
		a, err = asAny(NewRequest(r))

	case "response.http":
		w, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
		if err != nil {
			return nil, err
		}

		a, err = asAny(NewResponse(w))

	case "yaml":
		err = yaml.Unmarshal(b, &a)

	case "json":
		err = json.Unmarshal(b, &a)

	default:
		err = json.Unmarshal(b, &a)
	}
	if err != nil {
		err = fmt.Errorf("AnyParser.ParseError: kind=%s err=%w", kind, err)
	}
	return
}
