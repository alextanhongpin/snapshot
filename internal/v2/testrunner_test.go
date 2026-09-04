package v2_test

import (
	"testing"

	v2 "github.com/alextanhongpin/snapshot/internal/v2"
)

func TestTestRunner(t *testing.T) {
	type Data struct {
		Name string
	}

	r := v2.NewTestRunner(t)
	r.JSON(&Data{t.Name()})
	r.Struct(&Data{t.Name()})
}
