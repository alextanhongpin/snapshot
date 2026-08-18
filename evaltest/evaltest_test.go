package evaltest_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alextanhongpin/snapshot/evaltest"
)

func TestFilter(t *testing.T) {
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input string) (string, error) {
		return input, nil
	})
}

func TestEval(t *testing.T) {
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input int) (int, error) {
		return input + 1, nil
	})
}

func TestEval_complex(t *testing.T) {
	type User struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	evaltest.Run(t, func(t *testing.T, ctx context.Context, u User) (*User, error) {
		if u.Name == "" {
			return nil, errors.New("name is required")
		}
		if strings.Contains(evaltest.Name(ctx), "error") {
			return nil, errors.ErrUnsupported
		}
		u.ID = 1
		return &u, nil
	})
}

func TestEval_group(t *testing.T) {
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input int) (int, error) {
		evaltest.Log(ctx, "foo")
		evaltest.Log(ctx, "bar")
		return input, nil
	})
}
