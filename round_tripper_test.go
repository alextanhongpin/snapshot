package snapshot_test

import (
	"bytes"
	"io"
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
		snapshot.Output(t.Output()),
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
	s.Empty(b)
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
