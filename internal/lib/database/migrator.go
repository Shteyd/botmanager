package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Shteyd/disciplinebot/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var ErrNilDatabaseConn = errors.New("database connection is nil")

type Migrator struct {
	conn *sql.DB
}

type MigratorOptionFunc func(*MigratorOptions)

type MigratorOptions struct {
	database *sql.DB
}

func WithDatabase(db *sql.DB) MigratorOptionFunc {
	return func(opt *MigratorOptions) {
		opt.database = db
	}
}

func WithPGXPool(pool *pgxpool.Pool) MigratorOptionFunc {
	return func(opt *MigratorOptions) {
		opt.database = stdlib.OpenDBFromPool(pool)
	}
}

func NewMigrator(opts ...MigratorOptionFunc) (*Migrator, error) {
	var options MigratorOptions
	for _, opt := range opts {
		opt(&options)
	}

	if options.database == nil {
		return nil, ErrNilDatabaseConn
	}

	return &Migrator{
		conn: options.database,
	}, nil
}

func (m *Migrator) Up(ctx context.Context) error {
	provider, err := goose.NewProvider(goose.DialectPostgres, m.conn, migrations.FS)
	if err != nil {
		return fmt.Errorf("goose.NewProvider: %w", err)
	}

	_, err = provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("provider.Up: %w", err)
	}

	return nil
}
