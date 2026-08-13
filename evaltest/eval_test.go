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
	evaltest.Run(t, func(t *testing.T, ctx context.Context, u User) (int, error) {
		if u.Name == "" {
			return 0, errors.New("name is required")
		}
		return repo.Save(ctx, &u)
	})
}

type User struct {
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
