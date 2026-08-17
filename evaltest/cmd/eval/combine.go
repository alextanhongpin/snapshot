package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/alextanhongpin/snapshot/evaltest"
	"github.com/urfave/cli/v3"
)

// evaltest combine -i "foo bar baz" -i "1 2 3"
var combineCmd = &cli.Command{
	Name:  "combine",
	Usage: "generate input combinations",
	Flags: []cli.Flag{
		&cli.StringSliceFlag{
			Name:    "input",
			Usage:   "the input to combine, space separated",
			Aliases: []string{"i"},
		},
	},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		input := cmd.StringSlice("input")

		fmt.Println(input)
		fmt.Println(len(input))
		parts := make([][]string, len(input))
		for i, inp := range input {
			parts[i] = strings.Fields(inp)
			for j, p := range parts[i] {
				parts[i][j] = strings.TrimSpace(p)
			}
		}
		result := evaltest.Combination(parts...)

		for _, r := range result {
			fmt.Println(strings.Join(r, ", "))
		}
		return nil
	},
}
