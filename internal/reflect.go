package internal

import (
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
