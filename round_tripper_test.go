package snapshot_test

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/alextanhongpin/snapshot"
	"github.com/stretchr/testify/suite"
)

type RoundTripperSuite struct {
	suite.Suite
}

func (s *RoundTripperSuite) TestPostFormFile() {
	t := s.T()

	h := http.HandlerFunc(fileUploadHandler)
	ts := httptest.NewServer(h)
	defer ts.Close()

	client := ts.Client()

	imgData, err := imageData()
	s.NoError(err)

	// 2. Create a buffer to store the request body
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 3. Create a new form file field (e.g., "image") with the original filename
	part, err := writer.CreateFormFile("image", "image.gif")
	s.NoError(err)

	// 4. Copy the file's content to the form field
	_, err = io.Copy(part, bytes.NewReader(imgData))
	s.NoError(err)

	_ = writer.WriteField("name", "value")
	err = writer.Close()
	s.NoError(err)

	// Dump using round tripper (doesn't consume request body).
	client.Transport = snapshot.RoundTrip(t,
		client.Transport,
		snapshot.Ignore("$.response.header.Date[]", "$.request.header.Content-Type[]"), // For multipart/form-data, the boundary is always uniquely generated...
		snapshot.Output(t.Output()),
	)

	req, err := http.NewRequest(http.MethodPost, ts.URL, body)
	s.NoError(err)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := client.Do(req)
	s.NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	b, err := io.ReadAll(resp.Body)
	s.NoError(err)
	t.Log(string(b))
}

func (s *RoundTripperSuite) TestPostForm() {
	t := s.T()

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/done" {
			w.WriteHeader(http.StatusOK)

			return
		}
		r.ParseForm()

		http.Redirect(w, r, "/done", http.StatusSeeOther)
	})
	ts := httptest.NewServer(h)
	defer ts.Close()

	client := ts.Client()

	// Dump using round tripper (doesn't consume request body).
	client.Transport = snapshot.RoundTrip(t,
		client.Transport,
		snapshot.Ignore("$.response.header.Date[]", "$.request.header.Referer[]"),
	)

	data := url.Values{}
	data.Set("first_name", "John")
	data.Set("last_name", "Doe")
	data.Set("studentid", "E001")

	resp, err := client.PostForm(ts.URL, data)
	s.NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	b, err := io.ReadAll(resp.Body)
	s.NoError(err)
	t.Log(string(b))
}

func (s *RoundTripperSuite) TestRoundTrip() {
	t := s.T()

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	})
	ts := httptest.NewServer(h)
	defer ts.Close()

	body := strings.NewReader(`{"message": "hello world"}`)
	// Somehow using httptest.NewRequest doesn't work?
	// Post "http://127.0.0.1:60625": http: Request.RequestURI can't be set in client requests
	r, err := http.NewRequest("POST", ts.URL, body)
	s.NoError(err)

	// Dump using round tripper (doesn't consume request body).
	client := &http.Client{
		Transport: snapshot.RoundTrip(t,
			http.DefaultTransport,
			snapshot.Ignore("$.response.header.Date[]"),
			snapshot.Output(t.Output()),
		),
	}

	resp, err := client.Do(r)
	s.NoError(err)
	defer resp.Body.Close()

	s.Equal(http.StatusOK, resp.StatusCode)

	b, err := io.ReadAll(resp.Body)
	s.NoError(err)

	want := "Hello, World!"
	got := string(bytes.TrimSpace(b))
	s.Equal(want, got)
}

func TestRoundTripperSuite(t *testing.T) {
	suite.Run(t, new(RoundTripperSuite))
}
