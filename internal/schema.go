package internal

import (
	"encoding/json/v2"
	"strconv"

	"github.com/google/jsonschema-go/jsonschema"
)

type Typed[T any] struct {
	Schema   JSONSchemaString `json:"$schema,omitempty"`
	GoString string           `json:"$go_string,omitempty"`
	Data     T                `json:",embed" yaml:",inline"`
}

func NewTyped[T any](v T) *Typed[T] {
	schema, err := jsonschema.For[T](nil)
	if err != nil {
		panic(err)
	}

	return &Typed[T]{
		Schema: JSONSchemaString{Schema: schema},
		Data:   v,
	}
}

type JSONSchemaString struct {
	*jsonschema.Schema
}

func (j JSONSchemaString) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(j.Schema)
	if err != nil {
		return nil, err
	}
	return []byte(strconv.Quote(string(b))), nil
}

func (j *JSONSchemaString) UnmarshalJSON(b []byte) error {
	s, err := strconv.Unquote(string(b))
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(s), &j.Schema)
}
