package internal_test

import (
	"testing"

	"github.com/alextanhongpin/snapshot/internal"
)

func TestTestRunner(t *testing.T) {
	type Data struct {
		Name string
	}

	r := internal.NewTestRunner(t)
	r.JSON(&Data{t.Name()})
	r.Struct(&Data{t.Name()})
}
