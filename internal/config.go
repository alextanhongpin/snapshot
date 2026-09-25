package internal

import (
	"flag"
	"os"
	"strconv"

	"github.com/google/go-cmp/cmp"
)

var Update bool

func init() {
	flag.BoolVar(&Update, "snapshot.update", false, "update the snapshots")
}

type Config struct {
	CmpOpts   []cmp.Option
	Color     bool
	Update    bool
	Replacers Replacers
}

func DefaultConfig() *Config {
	update, _ := strconv.ParseBool(os.Getenv("SNAPSHOT_UPDATE"))
	return &Config{
		Color:  true,
		Update: update || Update,
	}
}
