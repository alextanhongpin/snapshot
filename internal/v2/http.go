package v2

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	StaticBoundary = "snapshot-static-boundary"

	_ json.Marshaler   = (*Request)(nil)
	_ json.Unmarshaler = (*Request)(nil)
	_ json.Marshaler   = (*Response)(nil)
	_ json.Unmarshaler = (*Response)(nil)
)

func NewHTTP(next http.Handler, tr *TestRunner) http.Handler {
	fn := func(rw http.ResponseWriter, r *http.Request) error {
		br, _, err := ReadRequestBody(r)
		if err != nil {
			return err
		}

		next.ServeHTTP(rw, r)

		// Reset body.
		_, _ = br.Seek(0, io.SeekStart)

		rr, ok := rw.(*httptest.ResponseRecorder)
		if !ok {
			return errors.New("not *httptest.ResponseRecorder")
		}
		w := rr.Result()

		_, err = ReadResponseBody(w)
		if err != nil {
			return err
		}

		tr.API(w, r)
		return nil
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			tr.t.Fatal(err)
		}
	})
}

type Request struct {
	r        *http.Request
	replacer Replacers
}

func NewRequest(r *http.Request, replacers ...Replacer) (*Request, error) {
	req := &Request{
		r:        r,
		replacer: Replacers(replacers),
	}
	err := req.Pretty()
	if err != nil {
		return nil, err
	}
	return req, nil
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

func (req *Request) Pretty() error {
	r := req.r
	if r.Body == nil {
		return nil
	}

	br, b, err := ReadRequestBody(r)
	if err != nil {
		return err
	}

	r.ParseMultipartForm(math.MaxInt64)
	br.Seek(0, io.SeekStart)

	if len(b) == 0 {
		return nil
	}
	if json.Valid(b) {
		b, err = indentJSON(b)
		if err != nil {
			return err
		}

		b = req.replacer.Replace(b)

		r.Body = io.NopCloser(bytes.NewBuffer(b))
		if r.Header.Get("Content-Length") != "" {
			r.Header.Set("Content-Length", strconv.Itoa(len(b)))
		}
		return nil
	}
	if r.MultipartForm != nil && len(r.MultipartForm.File) > 0 {
		bb := new(bytes.Buffer)
		err = convertMultipartFormToWriter(r, bb)
		if err != nil {
			return err
		}
		b = bb.Bytes()
	}
	if isBinaryData(b) {
		b = []byte(hashFileContent(b))
	}
	// E.g. form, html, text...
	r.Body = io.NopCloser(bytes.NewBuffer(b))
	if r.Header.Get("Content-Length") != "" {
		r.Header.Set("Content-Length", strconv.Itoa(len(b)))
	}
	return nil
}

func (req *Request) MarshalJSON() ([]byte, error) {
	r := req.r

	u, err := cloneURL(r.URL)
	if err != nil {
		return nil, err
	}

	var data requestJSON
	if r.Body != nil {
		br, b, err := ReadRequestBody(r)
		if err != nil {
			return nil, err
		}

		r.ParseMultipartForm(math.MaxInt64)
		br.Seek(0, io.SeekStart)

		if json.Valid(b) {
			data.Request.Body = b
		} else {
			// Normal html, image, csv etc will have issue unmarshaling as json.
			data.Request.Body = json.RawMessage([]byte(strconv.Quote(string(b))))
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

	body := data.Request.Body
	if isDoubleQuoted(string(body)) {
		s, err := strconv.Unquote(string(body))
		if err != nil {
			return err
		}
		body = []byte(s)
	}

	r.Body = io.NopCloser(bytes.NewReader(body))
	r.Header = data.Request.Header
	r.RequestURI = r.URL.RequestURI()
	r.Trailer = data.Request.Trailer
	r.URL.RawQuery = data.Request.Query.Encode()

	return nil
}

type Response struct {
	w        *http.Response
	replacer Replacers
}

func NewResponse(w *http.Response, replacers ...Replacer) (*Response, error) {
	res := &Response{
		w:        w,
		replacer: Replacers(replacers),
	}
	err := res.Pretty()
	if err != nil {
		return nil, err
	}
	return res, nil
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

func (res *Response) Pretty() error {
	w := res.w
	if w.Body == nil {
		return nil
	}
	b, err := io.ReadAll(w.Body)
	if err != nil {
		return err
	}
	_ = w.Body.Close()
	if len(b) == 0 {
		return nil
	}

	if json.Valid(b) {
		b, err := indentJSON(b)
		if err != nil {
			return err
		}
		b = res.replacer.Replace(b)

		w.Body = io.NopCloser(bytes.NewBuffer(b))

		if w.Header.Get("Content-Length") != "" {
			w.Header.Set("Content-Length", strconv.Itoa(len(b)))
		}
		return nil
	}
	if isBinaryData(b) {
		b = []byte(hashFileContent(b))
	}
	w.Body = io.NopCloser(bytes.NewBuffer(b))
	if w.Header.Get("Content-Length") != "" {
		w.Header.Set("Content-Length", strconv.Itoa(len(b)))
	}
	return nil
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

		if json.Valid(b) {
			data.Response.Body = b
		} else {
			// Normal html, image, csv etc will have issue unmarshaling as json.
			data.Response.Body = json.RawMessage([]byte(strconv.Quote(string(b))))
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

	body := data.Response.Body
	if isDoubleQuoted(string(body)) {
		s, err := strconv.Unquote(string(body))
		if err != nil {
			return err
		}
		body = []byte(s)
	}

	w.Body = io.NopCloser(bytes.NewBuffer(body))
	w.Header = data.Response.Header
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

func ReadRequestBody(r *http.Request) (*bytes.Reader, []byte, error) {
	if r.Body == nil {
		return nil, nil, nil
	}
	b, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, nil, err
	}
	err = r.Body.Close()
	if err != nil {
		return nil, nil, err
	}
	br := bytes.NewReader(b)
	r.Body = io.NopCloser(br)

	return br, b, nil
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

// convertMultipartFormToWriter takes an existing multipart.Form and writes it to a new io.Writer.
func convertMultipartFormToWriter(r *http.Request, outputWriter io.Writer) error {
	form := r.MultipartForm

	writer := multipart.NewWriter(outputWriter)
	defer writer.Close() // Close the writer to finalize the data

	if err := writer.SetBoundary(StaticBoundary); err != nil {
		return fmt.Errorf("failed to set boundary multipart writer: %w", err)
	}

	// 1. Add form values
	for key, values := range form.Value {
		for _, value := range values {
			if err := writer.WriteField(key, value); err != nil {
				return fmt.Errorf("failed to write field %s: %w", key, err)
			}
		}
	}

	// 2. Add form files
	for key, fileHeaders := range form.File {
		for _, fileHeader := range fileHeaders {
			// Open the uploaded file; it's an io.Reader
			file, err := fileHeader.Open()
			if err != nil {
				return fmt.Errorf("failed to open file %s: %w", fileHeader.Filename, err)
			}
			defer file.Close()

			b, err := io.ReadAll(file)
			if err != nil {
				return err
			}

			// Create a new part in the new multipart writer
			part, err := writer.CreateFormFile(key, fileHeader.Filename)
			if err != nil {
				return fmt.Errorf("failed to create form file part for %s: %w", fileHeader.Filename, err)
			}

			if isBinaryData(b) {
				b = []byte(hashFileContent(b))
			}

			// Copy the file content to the new writer part
			if _, err := io.Copy(part, bytes.NewReader(b)); err != nil {
				return fmt.Errorf("failed to copy file content for %s: %w", fileHeader.Filename, err)
			}
		}
	}

	// The writer must be closed to write the final boundary
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close multipart writer: %w", err)
	}
	r.Header.Set("Content-Type", writer.FormDataContentType())

	return nil
}

func hashFileContent(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("sha256:%x", hash)
}

func isBinaryData(data []byte) bool {
	return hasNullByte(data) || !isValidUTF8(data) || !isAsciiPrintable(data)
}

func hasNullByte(data []byte) bool {
	// The simplest heuristic is to check for a null byte (\x00). The presence of
	// a null byte often indicates binary data, as it is a control character
	// rarely found in standard text files.

	// bytes.IndexByte returns the index of the first instance of a byte, or -1 if not present.
	return bytes.IndexByte(data, 0x00) != -1
}

func isValidUTF8(data []byte) bool {
	// If you expect the data to be text, you can check if it is valid UTF-8. The unicode/utf8 package provides a function for this.
	// Valid reports whether the provided byte slice is a valid UTF-8 encoding.
	return utf8.Valid(data)
}

func isAsciiPrintable(data []byte) bool {
	// For a more robust check that the data is purely standard printable text, you can iterate through the bytes and use unicode.IsPrint as suggested on Stack Overflow:
	for _, b := range data {
		// Check if the byte corresponds to a printable ASCII character (32 to 126)
		// or common control characters (tab, newline, carriage return).
		if b < 32 && b != '\t' && b != '\n' && b != '\r' {
			return false // Found a non-printable control character
		}
	}
	return true // All bytes are printable ASCII or common control chars
}
