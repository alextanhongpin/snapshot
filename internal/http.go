package internal

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

func ReadResponseBody(w *http.Response) ([]byte, error) {
	if w.Body == nil {
		return nil, nil
	}
	b, err := io.ReadAll(w.Body)
	if err != nil {
		return nil, err
	}
	err = w.Body.Close()
	if err != nil {
		return nil, err
	}
	w.Body = io.NopCloser(bytes.NewReader(b))

	return b, nil
}

func ReadRequestBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	err = r.Body.Close()
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(b))

	return b, nil
}

type Request struct {
	URL     string          `json:"url"`
	Method  string          `json:"method"`
	Header  http.Header     `json:"header"`
	Body    json.RawMessage `json:"body"`
	Query   url.Values      `json:"query"`
	Trailer http.Header     `json:"trailer"`
}

func NewRequest(r *http.Request) (*Request, error) {
	var b []byte
	if r.Body != nil {
		var err error
		b, err = io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		_ = r.Body.Close()
	}

	return &Request{
		Header:  r.Header,
		Body:    b,
		Method:  r.Method,
		Query:   r.URL.Query(),
		Trailer: r.Trailer,
		URL:     r.URL.String(),
	}, nil
}

func (r *Request) CopyTo(hr *http.Request) error {
	hr.Header = r.Header
	hr.URL.RawQuery = r.Query.Encode()
	hr.RequestURI = hr.URL.RequestURI()
	hr.Trailer = r.Trailer
	body, err := indentJSON(r.Body)
	if err != nil {
		return err
	}
	hr.Body = io.NopCloser(bytes.NewReader(body))
	hr.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}

type Response struct {
	Body       json.RawMessage `json:"body"`
	Header     http.Header     `json:"header"`
	Status     string          `json:"status"`
	StatusCode int             `json:"statusCode"`
	Trailer    http.Header     `json:"trailer"`
}

func NewResponse(w *http.Response) (*Response, error) {
	var b []byte
	if w.Body != nil {
		var err error
		b, err = io.ReadAll(w.Body)
		if err != nil {
			return nil, err
		}
		_ = w.Body.Close()
	}

	return &Response{
		Body:       b,
		Header:     w.Header,
		Trailer:    w.Trailer,
		Status:     w.Status,
		StatusCode: w.StatusCode,
	}, nil
}

func (r *Response) CopyTo(w *http.Response) error {
	w.Header = r.Header
	w.Trailer = r.Trailer
	body, err := indentJSON(r.Body)
	if err != nil {
		return err
	}
	w.Body = io.NopCloser(bytes.NewReader(body))
	w.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}

type HTTP struct {
	Request  *Request  `json:"request"`
	Response *Response `json:"response"`
}

func NewHTTP(w *http.Response) (*HTTP, error) {
	req, err := NewRequest(w.Request)
	if err != nil {
		return nil, err
	}
	res, err := NewResponse(w)
	if err != nil {
		return nil, err
	}
	return &HTTP{Request: req, Response: res}, nil
}
