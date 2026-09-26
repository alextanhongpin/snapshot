package internal

import (
	"encoding/json/v2"
	"strconv"

	"github.com/goccy/go-yaml"
	"github.com/google/jsonschema-go/jsonschema"
)

type Typed[T any] struct {
	// JSONSchema representation of the struct allows us to catch changes in
	// schema.
	Schema JSONSchemaString `json:"$schema,omitempty"`
	// GoString is just a string representation of the type, if any.
	// Useful if the type can only be marshal in one direction, but unmarshaling
	// does not return back the same type.
	// Example when using StructCodec.
	GoString string `json:"$go_string,omitempty"`
	// The struct data type. Non-struct type will not have schema, as only
	// structs can be inlined.
	Data T `json:",embed" yaml:",inline"`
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

// JSONSchemaString allows us to store the entire schema as string to avoid
// creating large json structure.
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

func (j JSONSchemaString) MarshalYAML() ([]byte, error) {
	b, err := yaml.Marshal(j.Schema)
	if err != nil {
		return nil, err
	}
	return []byte(strconv.Quote(string(b))), nil
}

func (j *JSONSchemaString) UnmarshalYAML(b []byte) error {
	s, err := strconv.Unquote(string(b))
	if err != nil {
		return err
	}
	return yaml.Unmarshal([]byte(s), &j.Schema)
}
