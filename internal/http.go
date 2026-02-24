package internal

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

var (
	_ json.Marshaler   = (*Request)(nil)
	_ json.Unmarshaler = (*Request)(nil)
	_ json.Marshaler   = (*Response)(nil)
	_ json.Unmarshaler = (*Response)(nil)
)

type Request struct {
	r *http.Request
}

func NewRequest(r *http.Request) *Request {
	return &Request{r: r}
}

type requestJSON struct {
	Request struct {
		URL     string          `json:"url"`
		Method  string          `json:"method"`
		Header  http.Header     `json:"header"`
		Body    json.RawMessage `json:"body,omitempty"`
		Query   url.Values      `json:"query"`
		Trailer http.Header     `json:"trailer"`
	} `json:"request"`
}

func (req *Request) MarshalJSON() ([]byte, error) {
	r := req.r
	r.ParseMultipartForm(100 << 20) // 100 MB
	r.ParseForm()

	u, err := cloneURL(r.URL)
	if err != nil {
		panic(err)
	}

	var data requestJSON
	if r.Body != nil {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		_ = r.Body.Close()
		if len(b) > 0 {

			if json.Valid(b) {
				data.Request.Body = b
			} else {
				// E.g. form, html, text...
				data.Request.Body = json.RawMessage(strconv.Quote(string(b)))
			}
		}
	}

	data.Request.Header = r.Header
	data.Request.Method = r.Method
	data.Request.Query = r.URL.Query()
	data.Request.Trailer = r.Trailer
	u.RawQuery = "" // Remove query string from url.
	data.Request.URL = u.String()
	return json.Marshal(data)
}

func (req *Request) UnmarshalJSON(b []byte) error {
	r := req.r

	var data requestJSON
	if err := json.Unmarshal(b, &data); err != nil {
		return err
	}

	body, err := indentJSON(data.Request.Body)
	if err != nil {
		return err
	}

	if isDoubleQuoted(string(body)) {
		s, err := strconv.Unquote(string(body))
		if err != nil {
			return err
		}
		body = json.RawMessage(s)
	}

	r.Body = io.NopCloser(bytes.NewReader(body))
	r.Header = data.Request.Header
	r.Header.Set("Content-Length", strconv.Itoa(len(body)))
	r.RequestURI = r.URL.RequestURI()
	r.Trailer = data.Request.Trailer
	r.URL.RawQuery = data.Request.Query.Encode()

	return nil
}

type Response struct {
	w *http.Response
}

func NewResponse(w *http.Response) *Response {
	return &Response{w}
}

type responseJSON struct {
	Response struct {
		Body       json.RawMessage `json:"body,omitempty"`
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

		if len(b) > 0 {
			if json.Valid(b) {
				data.Response.Body = b
			} else {
				// E.g. text, html...
				data.Response.Body = json.RawMessage(strconv.Quote(string(b)))
			}
		}
	}

	data.Response.Header = w.Header
	data.Response.Status = w.Status
	data.Response.StatusCode = w.StatusCode
	data.Response.Trailer = w.Trailer
	b, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (r *Response) UnmarshalJSON(b []byte) error {
	w := r.w

	var data responseJSON
	if err := json.Unmarshal(b, &data); err != nil {
		return err
	}

	body, err := indentJSON(data.Response.Body)
	if err != nil {
		return err
	}

	if isDoubleQuoted(string(body)) {
		s, err := strconv.Unquote(string(body))
		if err != nil {
			return err
		}
		body = json.RawMessage(s)
	}
	w.Body = io.NopCloser(bytes.NewReader(body))
	w.Header = data.Response.Header
	w.Header.Set("Content-Length", strconv.Itoa(len(body)))
	w.Trailer = data.Response.Trailer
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

func isDoubleQuoted(s string) bool {
	// A quoted string must be at least 2 characters long (e.g., "").
	if len(s) < 2 {
		return false
	}
	return strings.HasPrefix(s, `"`) && strings.HasSuffix(s, `"`)
}

func cloneURL(url *url.URL) (*url.URL, error) {
	return url.Parse(url.String())
}
