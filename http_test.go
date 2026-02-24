package snapshot_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"text/template"

	"github.com/alextanhongpin/snapshot"
	"github.com/stretchr/testify/suite"
)

type HTTPSuite struct {
	suite.Suite
}

func (s *HTTPSuite) SetupTest() {
}

func (s *HTTPSuite) TestJSON() {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"id": 123}`))
	s.call(jsonHandler, r)
}

func (s *HTTPSuite) TestHTML() {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	s.call(htmlHandler, r)
}

func (s *HTTPSuite) TestQueryString() {
	r := httptest.NewRequest(http.MethodGet, "/?z=first&a=last&m=middle", strings.NewReader(`{}`))
	s.call(jsonHandler, r)
}

func (s *HTTPSuite) TestTrailer() {
	// httputil doesn't seem to dump response.
	s.T().Skip()

	r := httptest.NewRequest(http.MethodGet, "/uploads", nil)
	s.call(uploadHandler, r)
}

func (s *HTTPSuite) call(h http.HandlerFunc, r *http.Request) {
	t := s.T()

	wr := httptest.NewRecorder()

	snap := snapshot.New(t)
	hf := snap.HTTPFunc(h)
	hf.ServeHTTP(wr, r)

	w := wr.Result()
	_, err := io.ReadAll(w.Body)
	s.NoError(err)
	defer w.Body.Close()
}

func TestHTTPSuite(t *testing.T) {
	suite.Run(t, new(HTTPSuite))
}

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	type request struct {
		ID int `json:"id"`
	}

	var req request
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json;charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]any{
		"status": "ok",
	})
}

func htmlHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusAccepted)
	t := template.Must(template.New("").Parse(`<div>hello {{ . }}</div>`))
	t.Execute(w, "world")
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Declare the trailer header names
	w.Header().Set("Trailer", "Content-MD5") // Declare "Content-MD5" as a trailer

	// 2. Write the response body (example: a large file)
	// For demonstration, we just write a simple body. The key is that the body
	// must be sent with chunked encoding for trailers to work in HTTP/1.1
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "This is the response body.")

	// 3. Set the trailer value after the body is written
	// Note: The actual calculation of a checksum would happen while writing the body
	w.Header().Set("Content-MD5", "abcdef12345")
}

func fileUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Parse the multipart form data, limiting memory usage (e.g., to 10MB)
	// Larger files will be stored in temporary files on disk.
	r.ParseMultipartForm(10 << 20) // 10 MB limit

	// 2. Retrieve the file from the form data with the key "myFile"
	file, handler, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fmt.Fprintf(w, "File %s uploaded successfully! Size: %d bytes", handler.Filename, handler.Size)
}

func imageData() ([]byte, error) {
	data := `data:image/gif;base64,R0lGODlhAQABAIAAAP///wAAACH5BAEAAAAALAAAAAABAAEAAAICRAEAOw==`
	_, b64, _ := strings.Cut(data, "base64,")
	b, err := base64.StdEncoding.DecodeString(b64)
	return b, err
}
