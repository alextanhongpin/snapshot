package internal

import (
	"errors"
	"fmt"
	"reflect"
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

// SetAny takes a pointer to a variable and dynamically sets it to a new value.
func SetAny(targetPtr any, newValue any) error {
	val := reflect.ValueOf(targetPtr)

	// 1. Must be a pointer so we can modify the original underlying data
	if val.Kind() != reflect.Pointer {
		return errors.New("target must be a pointer")
	}

	// 2. Dereference the pointer to get the actual settable value
	elements := val.Elem()

	// 3. Check if the value can actually be mutated
	if !elements.CanSet() {
		return errors.New("target value is not settable")
	}

	// 4. Convert the new value into a reflect.Value
	newValObj := reflect.ValueOf(newValue)

	// 5. Ensure the types match or are assignable to prevent a panic
	if !newValObj.Type().AssignableTo(elements.Type()) {
		return fmt.Errorf("cannot assign type %s to %s", newValObj.Type(), elements.Type())
	}

	// 6. Set the value
	elements.Set(newValObj)
	return nil
}
