package snapshot_test

import (
	"math/rand"
	"testing"

	"github.com/alextanhongpin/snapshot"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func TestSnapshot(t *testing.T) {
	snap := snapshot.New(t, snapshot.WithFilters(map[string]string{
		`\d+`: `[REDACTED]`,
	}))
	snap.Snap(1)
	snap.Snap("foo bar")
	snap.Snap(&User{
		Name: "alice",
		Age:  rand.Intn(1000),
	})
	snap.Snap(rand.Intn(1000))
}
