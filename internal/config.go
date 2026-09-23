package internal

import (
	"flag"
	"os"
	"strconv"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/txtar"
)

var Update bool

func init() {
	flag.BoolVar(&Update, "snapshot.update", false, "update the snapshots")
}

type Config struct {
	CmpOpts []cmp.Option
	Color   bool
	Comparer
	Replacers
	Store  Store[txtar.File]
	Update bool
}

func DefaultConfig() *Config {
	update, _ := strconv.ParseBool(os.Getenv("SNAPSHOT_UPDATE"))
	return &Config{
		Color:  true,
		Store:  NewTxtarStore(),
		Update: update || Update,
	}
}
