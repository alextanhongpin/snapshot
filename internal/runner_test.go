package internal

import (
	"errors"
	"testing"

	"golang.org/x/tools/txtar"
)

func TestRunner(t *testing.T) {
	snap := NewRunner()
	err := snap.Snap("123")
	if err != nil {
		t.Fatal(err)
	}

	snap.snapshot = snap.received
	snap.received = new(txtar.Archive)
	err = snap.Snap("1234")

	var diffError *DiffError
	if !errors.As(err, &diffError) {
		t.Fatalf("want %v, got %v", diffError, err)
	}
	t.Log(diffError.Message)
}

func TestRunner_LocalOptions(t *testing.T) {
	type data struct {
		Name string `json:"name"`
	}

	snap := NewRunner(WithIgnore("foo"))
	err := snap.Snap(data{Name: "Alice"})
	if err != nil {
		t.Fatal(err)
	}
	err = snap.Snap(data{Name: "Alice"}, WithIgnore("foo"))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want %v, got %v", ErrNotFound, err)
	}
}
