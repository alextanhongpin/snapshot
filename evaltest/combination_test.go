package evaltest_test

import (
	"context"
	"testing"

	"github.com/alextanhongpin/snapshot/evaltest"
)

func TestCombination(t *testing.T) {
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input [][]string) (any, error) {
		return evaltest.Combination(input...), nil
	})
}
