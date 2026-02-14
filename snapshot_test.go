package snapshot_test

import (
	"math/rand"
	"testing"

	"github.com/alextanhongpin/snapshot"
)

type User struct {
	Name     string `json:"name"`
	Age      int    `json:"age"`
	Password string `json:"password"`
}

func TestSnapshot(t *testing.T) {
	snap := snapshot.New(t,
		snapshot.WithMaskFields("password"),
		snapshot.WithIgnoreFields("age"))
	snap.Snap(1)
	snap.Snap("foo bar")
	snap.Snap(&User{
		Name:     "alice",
		Age:      rand.Intn(1000),
		Password: "123456",
	})
}
