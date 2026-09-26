package internal

import (
	"testing"
)

func TestTextCodec(t *testing.T) {
	type User struct {
		Name string
	}

	codec := NewTextCodec()
	b, err := codec.Encode(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	var s string
	err = codec.Decode(b, &s)
	if err != nil {
		t.Fatal(err)
	}
	if s != t.Name() {
		t.Fatalf("want %s, got %s", t.Name(), s)
	}
}
