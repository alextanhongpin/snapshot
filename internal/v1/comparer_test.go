package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestComparer(t *testing.T) {
	t.Run("diff", func(t *testing.T) {
		c := NewComparer()
		assert.Error(t, c.Compare(1, 2))
	})

	t.Run("no diff", func(t *testing.T) {
		c := NewComparer()
		assert.NoError(t, c.Compare(1, 1))
	})

	t.Run("ignore", func(t *testing.T) {
		is := assert.New(t)

		c := NewComparer().
			On(func(key string) {
				is.Equal("ignore/id", key)
			}).
			Ignore("id")

		want := map[string]any{"id": 1}
		got := map[string]any{"id": 2}
		is.NoError(c.Compare(want, got))
	})

	t.Run("ignore slice", func(t *testing.T) {
		is := assert.New(t)

		c := NewComparer().
			On(func(key string) {
				is.Equal("ignore/id", key)
			}).
			Ignore("id")

		want := []any{map[string]any{"id": 1}}
		got := []any{map[string]any{"id": 2}}
		is.NoError(c.Compare(want, got))
	})

	t.Run("no ignore", func(t *testing.T) {
		c := NewComparer()
		want := map[string]any{"id": 1}
		got := map[string]any{"id": 2}

		var diffErr *DiffError
		assert.ErrorAs(t, c.Compare(want, got), &diffErr)
		t.Log(diffErr)
	})
}
