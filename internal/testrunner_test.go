package internal_test

import (
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

func TestTestRunner(t *testing.T) {
	runner := internal.NewTestRunner(t)
	runner.Snap("text", "foo")
}
