package evaltest_test

import (
	"context"
	"testing"

	"github.com/alextanhongpin/snapshot/evaltest"
)

func TestDuration(t *testing.T) {
	evaltest.Run(t, func(t *testing.T, ctx context.Context, input string) (any, error) {
		var d evaltest.Duration
		err := d.Parse(input)
		return d, err
	})
}
