package internal

import (
	"encoding/json"
	"fmt"
	"strings"
)

func getTypeName(v any) string {
	if v == nil {
		// Otherwise it will return "<nil>".
		return "nil"
	}

	parts := strings.Split(fmt.Sprintf("%T", v), ".")
	part := parts[len(parts)-1]
	return part
}

func asAny(v any) (a any, err error) {
	var b []byte
	b, err = json.Marshal(v)
	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(b, &a)
	return
}
