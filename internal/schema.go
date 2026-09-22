package internal

import (
	"encoding/json"

	"github.com/google/jsonschema-go/jsonschema"
)

type Typed[T any] struct {
	Schema   string `json:"$schema,omitempty"`
	GoString string `json:"$go_string,omitempty"`
	Data     T      `json:",embed,omitempty"`
}

func NewTyped[T any](v T) *Typed[T] {
	js, err := jsonschema.For[T](nil)
	if err != nil {
		panic(err)
	}
	b, err := json.Marshal(js)
	if err != nil {
		panic(err)
	}

	return &Typed[T]{
		Schema: string(b),
		Data:   v,
	}
}
