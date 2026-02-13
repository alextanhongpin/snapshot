package snapshot_test

import (
	"testing"

	"github.com/alextanhongpin/snapshot"
)

type User struct {
	Name string `json:"name"`
}

func TestSnapshot(t *testing.T) {
	snap := snapshot.New(t)
	snap.Snap(1)
	snap.Snap("foo bar")
	snap.Snap(&User{
		Name: "alice",
	})
}
