package v2_test

import (
	"fmt"

	v2 "github.com/alextanhongpin/snapshot/internal/v2"
)

func ExampleDeletePaths_paths() {
	m := map[string]any{
		"keyvalue": "key",
		"keymap": map[string]any{
			"key1":     "val1",
			"key2":     "val2",
			"keyarray": []any{"val1", "val2"},
			"keynestedarray": []any{
				map[string]any{
					"key1": "val1",
					"key2": "val2",
				},
			},
		},
		"keyarray": []any{"val1", "val2"},
		"keynestedarray": []any{
			map[string]any{
				"key1": "val1",
				"key2": "val2",
			},
		},
	}
	v2.DeletePaths(m, "$.keyvalue", "$.keymap.key1", "$.keymap.keyarray", "$.keymap.keynestedarray.key1", "$.keynestedarray.key1")
	fmt.Println(m)

	// Output:
	// map[keyarray:[val1 val2] keymap:map[key2:val2 keynestedarray:[map[key2:val2]]] keynestedarray:[map[key2:val2]]]
}

func ExampleDeletePaths_keys() {
	m := map[string]any{
		"keyvalue": "key",
		"keymap": map[string]any{
			"key1":     "val1",
			"key2":     "val2",
			"keyarray": []any{"val1", "val2"},
			"keynestedarray": []any{
				map[string]any{
					"key1": "val1",
					"key2": "val2",
				},
			},
		},
		"keyarray": []any{"val1", "val2"},
		"keynestedarray": []any{
			map[string]any{
				"key1": "val1",
				"key2": "val2",
			},
		},
	}
	v2.DeletePaths(m, "key1", "keynestedarray")
	fmt.Println(m)

	// Output:
	// map[keyarray:[val1 val2] keymap:map[key2:val2 keyarray:[val1 val2]] keyvalue:key]
}

func ExampleDeletePaths_pathkeys() {
	m := map[string]any{
		"keyvalue": "key",
		"keymap": map[string]any{
			"key1":     "val1",
			"key2":     "val2",
			"keyarray": []any{"val1", "val2"},
			"keynestedarray": []any{
				map[string]any{
					"key1": "val1",
					"key2": "val2",
				},
			},
		},
		"keyarray": []any{"val1", "val2"},
		"keynestedarray": []any{
			map[string]any{
				"key1": "val1",
				"key2": "val2",
			},
		},
	}
	v2.DeletePaths(m, "key2", "$.keyvalue", "$.keymap.key1", "$.keymap.keyarray", "$.keymap.keynestedarray.key1", "$.keynestedarray.key1")
	fmt.Println(m)

	// Output:
	// map[keyarray:[val1 val2] keymap:map[keynestedarray:[map[]]] keynestedarray:[map[]]]
}
