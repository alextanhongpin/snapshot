package internal

import (
	"context"
	"database/sql"
)

type SQL struct {
	Method string `json:"method"`
	Query  string `json:"query"`
	Args   []any  `json:"args"`
}

type DBTX interface {
	Exec(query string, args ...any) (sql.Result, error)
	Prepare(query string) (*sql.Stmt, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row

	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type recorder interface {
	Record(method, query string, args ...any)
}

type recorderFunc func(method, query string, args ...any)

func (rf recorderFunc) Record(method, query string, args ...any) {
	// TODO: Change to map.
	rf(method, query, args...)
}

type DB struct {
	db  DBTX
	rec recorder
}

func NewDB(db DBTX, rec recorder) *DB {
	return &DB{db: db, rec: rec}
}

func (d *DB) Exec(query string, args ...any) (sql.Result, error) {
	d.rec.Record("exec", query, args...)

	return d.db.Exec(query, args...)
}

func (d *DB) Prepare(query string) (*sql.Stmt, error) {
	d.rec.Record("prepare", query)

	return d.db.Prepare(query)
}

func (d *DB) Query(query string, args ...any) (*sql.Rows, error) {
	d.rec.Record("query", query, args...)

	return d.db.Query(query, args...)
}

func (d *DB) QueryRow(query string, args ...any) *sql.Row {
	d.rec.Record("query_row", query, args...)

	return d.db.QueryRow(query, args...)
}

func (d *DB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	d.rec.Record("exec_context", query, args...)

	return d.db.ExecContext(ctx, query, args...)
}

func (d *DB) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	d.rec.Record("prepare_context", query)

	return d.db.PrepareContext(ctx, query)
}

func (d *DB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	d.rec.Record("query_context", query, args...)

	return d.db.QueryContext(ctx, query, args...)
}

func (d *DB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	d.rec.Record("query_row_context", query, args...)

	return d.db.QueryRowContext(ctx, query, args...)
}
