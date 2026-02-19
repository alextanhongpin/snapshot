package internal

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
)

type impl interface {
	formattable
	parser
	json.Marshaler
	json.Unmarshaler
}

type Request struct {
	r *http.Request
}

var (
	_ impl = (*Request)(nil)
	_ impl = (*Response)(nil)
)

func NewRequest(r *http.Request) *Request {
	return &Request{r: r}
}

func (r *Request) Format() ([]byte, string, error) {
	b, err := httputil.DumpRequest(r.r, true)
	if err != nil {
		return nil, "", err
	}

	return b, "http", nil
}

func (req *Request) Parse(b []byte) (any, error) {
	r, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(b)))
	if err != nil {
		return nil, err
	}
	return asAny(NewRequest(r))
}

type requestJSON struct {
	Request struct {
		URL     string          `json:"url"`
		Method  string          `json:"method"`
		Header  http.Header     `json:"header"`
		Body    json.RawMessage `json:"body"`
		Query   url.Values      `json:"query"`
		Trailer http.Header     `json:"trailer"`
	} `json:"request"`
}

func (req *Request) MarshalJSON() ([]byte, error) {
	r := req.r

	var data requestJSON
	if r.Body != nil {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		_ = r.Body.Close()
		data.Request.Body = b
	}

	data.Request.Header = r.Header
	data.Request.Method = r.Method
	data.Request.Query = r.URL.Query()
	data.Request.Trailer = r.Trailer
	data.Request.URL = r.URL.String()
	return json.Marshal(data)
}

func (req *Request) UnmarshalJSON(b []byte) error {
	var data requestJSON
	if err := json.Unmarshal(b, &data); err != nil {
		return err
	}
	r := req.r

	r.Header = data.Request.Header
	r.URL.RawQuery = data.Request.Query.Encode()
	r.RequestURI = r.URL.RequestURI()
	r.Trailer = data.Request.Trailer
	body, err := indentJSON(data.Request.Body)
	if err != nil {
		return err
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	r.Header.Set("Content-Length", strconv.Itoa(len(body)))

	return nil
}

type Response struct {
	w *http.Response
}

func NewResponse(w *http.Response) *Response {
	return &Response{w}
}

func (r *Response) Format() ([]byte, string, error) {
	b, err := httputil.DumpResponse(r.w, true)
	if err != nil {
		return nil, "", err
	}

	return b, "http", nil
}

func (r *Response) Parse(b []byte) (any, error) {
	w, err := http.ReadResponse(bufio.NewReader(bytes.NewReader(b)), nil)
	if err != nil {
		return nil, err
	}

	return asAny(NewResponse(w))
}

type responseJSON struct {
	Response struct {
		Body       json.RawMessage `json:"body"`
		Header     http.Header     `json:"header"`
		Status     string          `json:"status"`
		StatusCode int             `json:"statusCode"`
		Trailer    http.Header     `json:"trailer"`
	} `json:"response"`
}

func (res *Response) MarshalJSON() ([]byte, error) {
	w := res.w

	var data responseJSON

	if w.Body != nil {
		b, err := io.ReadAll(w.Body)
		if err != nil {
			return nil, err
		}
		_ = w.Body.Close()
		data.Response.Body = b
	}

	data.Response.Header = w.Header
	data.Response.Trailer = w.Trailer
	data.Response.Status = w.Status
	data.Response.StatusCode = w.StatusCode
	return json.Marshal(data)
}

func (r *Response) UnmarshalJSON(b []byte) error {
	var data responseJSON
	if err := json.Unmarshal(b, &data); err != nil {
		return err
	}

	r.w.Header = data.Response.Header
	r.w.Trailer = data.Response.Trailer
	body, err := indentJSON(data.Response.Body)
	if err != nil {
		return err
	}
	r.w.Body = io.NopCloser(bytes.NewReader(body))
	r.w.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}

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
