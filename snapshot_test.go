package snapshot_test

import (
	"flag"
	"math/rand"
	"os"
	"testing"

	"github.com/alextanhongpin/snapshot"
	"github.com/alextanhongpin/snapshot/internal"
)

var (
	update bool
)

func TestMain(m *testing.M) {
	flag.BoolVar(&update, "update", false, "update the snapshot")
	flag.Parse()

	os.Exit(m.Run())
}

type User struct {
	Name     string  `json:"name"`
	Age      int     `json:"age"`
	Password string  `json:"password"`
	Friends  []*User `json:"friends"`
}

func TestSnapshot(t *testing.T) {
	snap := snapshot.New(t,
		snapshot.WithUpdate(update),
		snapshot.WithFormatter(internal.NewJsonFormatter(
			internal.WithMaskFields("password"),
			internal.WithRemoveFields("age"),
		)),
	)
	snap.Snap(1)
	snap.Snap("foo bar")
	alice := &User{
		Name:     "alice",
		Age:      rand.Intn(1000),
		Password: "123456",
	}
	bob := &User{
		Name:     "bob",
		Age:      rand.Intn(1000),
		Password: "123456",
		Friends:  []*User{alice},
	}
	snap.Snap(alice)
	snap.Snap(bob)
}
