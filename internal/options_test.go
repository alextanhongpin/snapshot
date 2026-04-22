package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOptions_global(t *testing.T) {
	t.Run("visited mask", func(t *testing.T) {
		runner := NewRunner(WithMask("id"))
		err := runner.JSON(map[string]any{
			"id": 1,
		})
		is := assert.New(t)
		is.NoError(err)
		is.NoError(runner.Err())
	})

	t.Run("not visited mask", func(t *testing.T) {
		runner := NewRunner(WithMask("id"))
		err := runner.JSON(map[string]any{
			"di": 1,
		})
		is := assert.New(t)
		is.NoError(err)
		is.ErrorContains(runner.Err(), "not found: masked id")
	})

	t.Run("visited ignore", func(t *testing.T) {
		runner := NewRunner(WithIgnore("id"))
		err := runner.JSON(map[string]any{
			"id": 1,
		})
		is := assert.New(t)
		is.NoError(err)
		is.NoError(runner.Err())
	})

	t.Run("not visited ignore", func(t *testing.T) {
		runner := NewRunner(WithIgnore("id"))
		err := runner.JSON(map[string]any{
			"di": 1,
		})
		is := assert.New(t)
		is.NoError(err)
		is.ErrorContains(runner.Err(), "not found: ignore id")
	})
}

func TestOptions_local(t *testing.T) {
	t.Run("visited mask", func(t *testing.T) {
		runner := NewRunner()
		err := runner.JSON(map[string]any{
			"id": 1,
		}, WithMask("id"))
		is := assert.New(t)
		is.NoError(err)
		is.NoError(runner.Err())
	})

	t.Run("not visited mask", func(t *testing.T) {
		runner := NewRunner()
		err := runner.JSON(map[string]any{
			"di": 1,
		}, WithMask("id"))
		is := assert.New(t)
		is.ErrorContains(err, "not found: masked id")
		is.NoError(runner.Err())
	})

	t.Run("visited ignore", func(t *testing.T) {
		runner := NewRunner()
		err := runner.JSON(map[string]any{
			"id": 1,
		}, WithIgnore("id"))
		is := assert.New(t)
		is.NoError(err)
		is.NoError(runner.Err())
	})

	t.Run("not visited ignore", func(t *testing.T) {
		runner := NewRunner()
		err := runner.JSON(map[string]any{
			"di": 1,
		}, WithIgnore("id"))
		is := assert.New(t)
		is.ErrorContains(err, "not found: ignore id")
		is.NoError(runner.Err())
	})
}
