package evaltest_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alextanhongpin/snapshot/evaltest"
)

func TestEval(t *testing.T) {
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input int) (int, error) {
		return input + 1, nil
	})
}

func TestEval_complex(t *testing.T) {
	repo := new(mockRepo)
	evaltest.Run(t, func(t *testing.T, ctx context.Context, u User) (*User, error) {
		if u.Name == "" {
			return nil, errors.New("name is required")
		}
		id, err := repo.Save(ctx, &u)
		if err != nil {
			return nil, err
		}
		u.ID = id
		return &u, nil
	})
}

func TestEval_group(t *testing.T) {
	evaltest.Run(t, func(t *testing.T, ctx context.Context, n int) (any, error) {
		eval := evaltest.FromContext(ctx)
		eval.Record("run_1", n, n+1, nil)
		eval.Record("run_2", n, n+2, nil)
		return n, nil
	})
}

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type mockRepo struct{}

func (r *mockRepo) Save(ctx context.Context, u *User) (int, error) {
	eval := evaltest.FromContext(ctx)
	if strings.Contains(eval.Name(), "error") {
		err := errors.New("saving user")
		eval.Record("repo.Save", u, 0, err)
		return 0, err
	}
	id := 1
	eval.Record("repo.Save", u, id, nil)
	return id, nil
}
