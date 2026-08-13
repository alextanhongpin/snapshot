package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"

	"github.com/alextanhongpin/snapshot/evaltest"
	"github.com/urfave/cli/v3"
)

//go:embed templates/*.html
var templates embed.FS

var reportCmd = &cli.Command{
	Name:  "report",
	Usage: "report",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:     "input",
			Usage:    "the path to input file",
			Aliases:  []string{"i"},
			Required: true,
		},
		&cli.StringFlag{
			Name:    "output",
			Usage:   "the output file",
			Aliases: []string{"o"},
		},
	},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		input := cmd.String("input")
		output := cmd.String("output")
		if ext := filepath.Ext(input); ext != ".yaml" {
			return fmt.Errorf("unsupported file extension: %s", ext)
		}
		b, err := os.ReadFile(input)
		if err != nil {
			return err
		}
		var out io.Writer
		if output == "" {
			out = os.Stdout
		} else {
			f, err := os.Create(output)
			if err != nil {
				return err
			}
			defer func() {
				f.Close()
			}()
			out = f
		}

		r := bytes.NewReader(b)
		codec := evaltest.NewYAMLCodec()
		tests, err := evaltest.Load[any, any](codec, r, nil)
		if err != nil {
			return err
		}
		t := template.Must(template.New("").Funcs(template.FuncMap{
			"json": func(v any) (string, error) {
				b, err := json.MarshalIndent(v, "", " ")
				if err != nil {
					return "", err
				}
				return string(b), nil
			},
			"inc": func(i int) int {
				return i + 1
			},
		}).ParseFS(templates, "templates/*.html"))
		return t.ExecuteTemplate(out, "base.html", tests)
	},
}
