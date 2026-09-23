package internal_test

import (
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

func TestYAMLCodec(t *testing.T) {
	runYAML(t, "foo")
	runYAML(t, 42)
	runYAML(t, true)
	type User struct {
		Name string
		Age  int
	}
	runYAML(t, User{Name: "foo", Age: 10})
}

func runYAML[T comparable](t *testing.T, v T) {
	t.Helper()

	codec := internal.NewYAMLCodec[T]()
	b, err := codec.Encode(v)
	if err != nil {
		t.Fatal(err)
	}
	got, err := codec.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if v != got {
		t.Fatalf("want %v, got %v", v, got)
	}
	t.Log(string(b))
	t.Log(got)
}
