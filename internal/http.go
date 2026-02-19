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
	r *http.Request
}

var (
	_ updatable = (*Request)(nil)
	_ updatable = (*Response)(nil)
)

func NewRequest(r *http.Request) *Request {
	return &Request{r: r}
}

func (r *Request) Update(fn func(any) error) error {
	e, err := NewEditableRequest(r.r)
	if err != nil {
		return err
	}
	req := &requestData{e}
	err = fn(req)
	if err != nil {
		return err
	}

	r.r.Header = req.Request.Header
	r.r.URL.RawQuery = req.Request.Query.Encode()
	r.r.RequestURI = r.r.URL.RequestURI()
	r.r.Trailer = req.Request.Trailer
	body, err := indentJSON(req.Request.Body)
	if err != nil {
		return err
	}
	r.r.Body = io.NopCloser(bytes.NewReader(body))
	r.r.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}

type EditableRequest struct {
	URL     string          `json:"url"`
	Method  string          `json:"method"`
	Header  http.Header     `json:"header"`
	Body    json.RawMessage `json:"body"`
	Query   url.Values      `json:"query"`
	Trailer http.Header     `json:"trailer"`
}

func NewEditableRequest(r *http.Request) (*EditableRequest, error) {
	var b []byte
	if r.Body != nil {
		var err error
		b, err = io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		_ = r.Body.Close()
	}

	return &EditableRequest{
		Header:  r.Header,
		Body:    b,
		Method:  r.Method,
		Query:   r.URL.Query(),
		Trailer: r.Trailer,
		URL:     r.URL.String(),
	}, nil
}

type Response struct {
	w *http.Response
}

func NewResponse(w *http.Response) *Response {
	return &Response{w}
}

func (r *Response) Update(fn func(any) error) error {
	e, err := NewEditableResponse(r.w)
	if err != nil {
		return err
	}
	resp := &responseData{e}
	err = fn(resp)
	if err != nil {
		return err
	}

	r.w.Header = resp.Response.Header
	r.w.Trailer = resp.Response.Trailer
	body, err := indentJSON(resp.Response.Body)
	if err != nil {
		return err
	}
	r.w.Body = io.NopCloser(bytes.NewReader(body))
	r.w.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}

type EditableResponse struct {
	Body       json.RawMessage `json:"body"`
	Header     http.Header     `json:"header"`
	Status     string          `json:"status"`
	StatusCode int             `json:"statusCode"`
	Trailer    http.Header     `json:"trailer"`
}

func NewEditableResponse(w *http.Response) (*EditableResponse, error) {
	var b []byte
	if w.Body != nil {
		var err error
		b, err = io.ReadAll(w.Body)
		if err != nil {
			return nil, err
		}
		_ = w.Body.Close()
	}

	return &EditableResponse{
		Body:       b,
		Header:     w.Header,
		Trailer:    w.Trailer,
		Status:     w.Status,
		StatusCode: w.StatusCode,
	}, nil
}
