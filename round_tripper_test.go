package snapshot_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alextanhongpin/snapshot"
)

func TestSnapshot_RoundTrip(t *testing.T) {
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
	if err != nil {
		t.Fatal(err)
	}

	// Dump using round tripper (doesn't consume request body).
	client := &http.Client{
		Transport: snapshot.RoundTrip(t,
			http.DefaultTransport,
			snapshot.Ignore("$.response.header.Date[]"),
			snapshot.Output(t.Output()),
		),
	}

	resp, err := client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want ok, got %s", resp.Status)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	want := "Hello, World!"
	got := string(bytes.TrimSpace(b))
	if want != got {
		t.Fatalf("want %s, got %s", want, got)
	}
}
