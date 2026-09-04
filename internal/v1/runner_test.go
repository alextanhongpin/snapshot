package internal

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEncoder_Text(t *testing.T) {
	snap := NewRunner()
	err := snap.Text("123")
	assert.NoError(t, err)
}

func TestRunner(t *testing.T) {
	snap := NewRunner()
	prev, err := snap.Dump("123")

	is := assert.New(t)
	is.NoError(err)

	curr, err := snap.Dump("1234")
	is.NoError(err)

	err = snap.Compare(prev, curr)

	var diffError *DiffError
	is.ErrorAs(err, &diffError)
	t.Log(diffError.Message)
}

func TestRunner_LocalOptions(t *testing.T) {
	type data struct {
		Name string `json:"name"`
	}

	snap := NewRunner(WithIgnore("foo"))
	err := snap.JSON(data{Name: "Alice"})
	if err != nil {
		t.Fatal(err)
	}
	err = snap.JSON(data{Name: "Alice"}, WithIgnore("foo"))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want %v, got %v", ErrNotFound, err)
	}
}
