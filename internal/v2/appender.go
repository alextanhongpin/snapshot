package v2

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/tools/txtar"
)

type Log struct {
	archive *txtar.Archive
	loaded  int
	offset  int
}

var _ Appender[txtar.File] = (*Log)(nil)

func NewLog() *Log {
	return &Log{
		archive: new(txtar.Archive),
	}
}

func (l *Log) SetOffset(offset int) {
	l.offset = offset
	l.loaded = len(l.archive.Files)
}

func (l *Log) Archive() *txtar.Archive {
	return l.archive
}

func (l *Log) SetArchive(archive *txtar.Archive) {
	l.archive = archive
	l.loaded = len(archive.Files)
	l.offset = 0
}

func (l *Log) Read(file string) error {
	err := os.MkdirAll(filepath.Dir(file), 0o755)
	if err != nil {
		return err
	}

	// Init runner from history.
	archive, err := txtar.ParseFile(file)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		archive = new(txtar.Archive)
		archive.Comment = fmt.Appendf(nil, "Created %s", time.Now().Format(time.DateTime))
	}
	l.SetArchive(archive)
	return nil
}

func (l *Log) Write(file string) error {
	if l.loaded == l.offset {
		return nil
	}
	return os.WriteFile(file, txtar.Format(l.archive), 0o644)
}

func (l *Log) Append(curr txtar.File, cmp func(prev, curr txtar.File) error) error {
	if l.offset < l.loaded {
		prev := l.archive.Files[l.offset]
		if err := cmp(prev, curr); err != nil {
			return err
		}
		l.offset++
		return nil
	}
	l.archive.Files = append(l.archive.Files, curr)
	l.offset = len(l.archive.Files)
	return nil
}
