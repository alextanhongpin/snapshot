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
