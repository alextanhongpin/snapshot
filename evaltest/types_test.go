package evaltest_test

import (
	"context"
	"testing"

	"github.com/alextanhongpin/snapshot/evaltest"
)

func TestDuration(t *testing.T) {
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input evaltest.Duration) (evaltest.Duration, error) {
		return input, nil
	})
}
