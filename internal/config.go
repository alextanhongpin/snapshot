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
	Codec     MultiCodec
	Color     bool
	Replacers Replacers
	Update    bool
}

func DefaultConfig() *Config {
	update, _ := strconv.ParseBool(os.Getenv("SNAPSHOT_UPDATE"))
	return &Config{
		Codec:  DefaultCodec(),
		Color:  true,
		Update: update || Update,
	}
}
