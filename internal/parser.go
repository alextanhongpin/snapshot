package internal

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"go.yaml.in/yaml/v4"
)

type parser interface {
	Parse(b []byte, kind string) (any, error)
}

var _ parser = (*Parser)(nil)

type Parser struct {
	parsers []parser
}

func NewParser() *Parser {
	return &Parser{
		parsers: []parser{
			new(JsonParser),
			new(RequestParser),
			new(ResponseParser),
			new(YamlParser),
		},
	}
}

func (p *Parser) Add(parsers ...parser) *Parser {
	p.parsers = append(p.parsers, parsers...)
	return p
}

func (p *Parser) Set(parsers ...parser) *Parser {
	p.parsers = parsers
	return p
}

func (p *Parser) Parse(b []byte, kind string) (any, error) {
	for _, parser := range p.parsers {
		a, err := parser.Parse(b, kind)
		if errors.Is(err, errors.ErrUnsupported) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("Parser.ParseError: kind=%s err=%w", kind, err)
		}
		return a, nil
	}

	return nil, fmt.Errorf("Parser.ParseError: kind=%s err=%w", kind, errors.ErrUnsupported)
}

type YamlParser struct{}

func (p *YamlParser) Parse(b []byte, kind string) (a any, err error) {
	if kind != KindYAML {
		return nil, errors.ErrUnsupported
	}
	err = yaml.Unmarshal(b, &a)
	return
}

type JsonParser struct{}

func (p *JsonParser) Parse(b []byte, kind string) (a any, err error) {
	if kind != KindJSON {
		return nil, errors.ErrUnsupported
	}
	err = json.Unmarshal(b, &a)
	return
}

type RequestParser struct{}

func (p *RequestParser) Parse(b []byte, kind string) (a any, err error) {
	if kind != KindRequestHTTP {
		return nil, errors.ErrUnsupported
	}
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return nil, err
	}
	// Exclude content-length since the value could be dynamic.
	r.Header.Del("Content-Length")
	a, err = asAny(NewRequest(r))
	return
}

type ResponseParser struct{}

func (p *ResponseParser) Parse(b []byte, kind string) (a any, err error) {
	if kind != KindResponseHTTP {
		return nil, errors.ErrUnsupported
	}
	b = bytes.TrimSpace(b)
	b = append(b, '\n', '\n')
	r, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}
	a, err = asAny(NewResponse(r))
	return
}
