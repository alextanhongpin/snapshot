package internal

import (
	"errors"
	"fmt"
	"strings"
)

type Map = map[string]any

// SetXX only sets if the key already exists.
func SetXX(v any, key string, value any) error {
	keys := strings.Split(key, ".")
	m, ok := v.(map[string]any)
	if !ok {
		return errors.New("not a map")
	}
	return setxx(m, keys, value)
}

func setxx(m Map, keys []string, value any) error {
	switch len(keys) {
	case 0:
		return errors.New("no key")
	case 1:
		key := keys[0]
		_, ok := m[key]
		if !ok {
			return fmt.Errorf("key does not exist: %s", key)
		}
		m[key] = value
		return nil
	default:
		key := keys[0]
		keys = keys[1:]
		switch t := m[key].(type) {
		case Map:
			return setxx(t, keys, value)
		case []Map:
			var err error
			for _, m := range t {
				err = setxx(m, keys, value)
				if err != nil {
					return err
				}
			}
			return nil
		default:
			return fmt.Errorf("invalid type: %T", t)
		}
	}
}
