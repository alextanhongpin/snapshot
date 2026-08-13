package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/alextanhongpin/core/http/server"
	"github.com/alextanhongpin/snapshot/evaltest"
	"github.com/urfave/cli/v3"
)

var funcMaps = template.FuncMap{
	"dict": func(values ...any) (map[string]any, error) {
		if len(values)%2 != 0 {
			return nil, fmt.Errorf("invalid dict call: must have even number of arguments")
		}
		dict := make(map[string]any)
		for i := 0; i < len(values); i += 2 {
			key, ok := values[i].(string)
			if !ok {
				return nil, fmt.Errorf("dict keys must be strings")
			}
			dict[key] = values[i+1]
		}
		return dict, nil
	},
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
}

var serveCmd = &cli.Command{
	Name:  "serve",
	Usage: "serve",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:     "dir",
			Usage:    "the directory containing the evals",
			Aliases:  []string{"d"},
			Required: true,
		},
		&cli.StringFlag{
			Name:    "addr",
			Usage:   "the addr to serve",
			Aliases: []string{"p"},
			Value:   ":8080",
		},
	},
	Action: func(ctx context.Context, cmd *cli.Command) error {
		dir := cmd.String("dir")
		addr := cmd.String("addr")
		if ok, err := exists(dir); !ok {
			return err
		}
		slog.Info("reading", "dir", dir)

		t := template.Must(template.New("").Funcs(funcMaps).ParseFS(templates, "templates/*.html"))

		dirFS := os.DirFS(dir)
		entries, err := fs.ReadDir(dirFS, ".")
		if err != nil {
			return err
		}
		var files []string
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if entry.Name() == ".evaltest.yaml" {
				continue
			}
			files = append(files, entry.Name())
		}
		links := make([]string, len(files))
		for i, file := range files {
			links[i] = fmt.Sprintf(`<p><b>%d. </b><a href="/%s">%s</a></p>`, i+1, file, file)
		}
		linksHTML := strings.Join(links, "\n")

		mux := http.NewServeMux()
		mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(linksHTML))
		})

		mux.HandleFunc("GET /{file}", func(w http.ResponseWriter, r *http.Request) {
			path := r.PathValue("file")
			b, err := fs.ReadFile(dirFS, path)
			if err != nil {
				slog.Error("reading file", "path", path)
				http.Redirect(w, r, "/", http.StatusMovedPermanently)
				return
			}

			reader := bytes.NewReader(b)
			codec := evaltest.NewYAMLCodec()
			tests, err := evaltest.Load[evaltest.Test[any]](codec, reader)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			err = t.ExecuteTemplate(w, "base.html", tests)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		})

		slog.Info("listening to server", "addr", addr)
		server.ListenAndServe(addr, mux)
		return nil
	},
}

func exists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err == nil {
		return info.IsDir(), nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err // Returns other errors like permission denied
}
