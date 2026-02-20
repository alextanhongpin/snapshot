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
	r, err := http.NewRequest("POST", ts.URL, body)
	if err != nil {
		t.Fatal(err)
	}

	// Dump using round tripper (doesn't consume request body).
	snap := snapshot.New(t,
		snapshot.WithIgnore("$.response.header.Date[]"),
		snapshot.WithOutput(t.Output()),
	)
	client := &http.Client{
		Transport: snap.RoundTrip(http.DefaultTransport),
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
