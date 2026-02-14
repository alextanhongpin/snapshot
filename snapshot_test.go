package snapshot_test

import (
	"flag"
	"math/rand"
	"os"
	"testing"

	"github.com/alextanhongpin/snapshot"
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
	Name     string `json:"name"`
	Age      int    `json:"age"`
	Password string `json:"password"`
}

func TestSnapshot(t *testing.T) {
	snap := snapshot.New(t,
		snapshot.WithIgnoreFields("age"),
		snapshot.WithMaskFields("password"),
		snapshot.WithUpdate(update),
	)
	snap.Snap(1)
	snap.Snap("foo bar")
	snap.Snap(&User{
		Name:     "alice",
		Age:      rand.Intn(1000),
		Password: "123456",
	})
}
