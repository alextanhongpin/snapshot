package internal

import (
	"testing"
)

func TestYAMLCodec(t *testing.T) {
	type User struct {
		Name string
	}

	codec := NewYAMLCodec()
	b, err := codec.Encode(&User{Name: t.Name()})
	if err != nil {
		t.Fatal(err)
	}
	u := Make[*User]()
	err = codec.Decode(b, u)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(u)
}
