package internal

import (
	"bytes"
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

func indentJSON(b []byte) ([]byte, error) {
	if !json.Valid(b) {
		return b, nil
	}

	var bb bytes.Buffer
	err := json.Indent(&bb, b, "", "  ")
	if err != nil {
		return nil, err
	}

	return bb.Bytes(), nil
}

func fieldsOrPaths(vals []string) (fields []string, paths []string) {
	for _, s := range vals {
		if after, ok := strings.CutPrefix(s, "$."); ok {
			paths = append(paths, after)
		} else {
			fields = append(fields, after)
		}
	}
	return
}
