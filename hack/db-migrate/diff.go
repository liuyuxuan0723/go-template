package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"time"

	"ariga.io/atlas/sql/migrate"
	atlasmysql "ariga.io/atlas/sql/mysql"
	atlassqlite "ariga.io/atlas/sql/sqlite"
	"github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"

	"github.com/liuyuxuan0723/go-template/internal/config"
)

func writeDiff(ctx context.Context, output io.Writer, dialect string, devDSN string) (err error) {
	db, driver, err := openScratch(dialect, devDSN)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	if dialect == config.DriverMySQL {
		unlock, lockErr := driver.Lock(ctx, "go-template-schema-diff", 10*time.Second)
		if lockErr != nil {
			return lockErr
		}
		defer func() { err = errors.Join(err, unlock()) }()
	}
	restore, err := driver.Snapshot(ctx)
	if err != nil {
		return fmt.Errorf("schema diff requires an empty scratch database: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		err = errors.Join(err, restore(cleanup))
	}()

	if err := replay(ctx, db, dialect); err != nil {
		return fmt.Errorf("replay %s migrations: %w", dialect, err)
	}
	before, err := driver.InspectSchema(ctx, "", nil)
	if err != nil {
		return err
	}
	if err := restore(ctx); err != nil {
		return err
	}

	desired, err := schemaStatements(dialect)
	if err != nil {
		return err
	}
	for _, statement := range desired {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("build desired %s schema: %w", dialect, err)
		}
	}
	after, err := driver.InspectSchema(ctx, "", nil)
	if err != nil {
		return err
	}
	changes, err := driver.SchemaDiff(before, after)
	if err != nil {
		return err
	}
	plan, err := driver.PlanChanges(ctx, "schema_diff", changes, func(options *migrate.PlanOptions) {
		qualifier := ""
		options.SchemaQualifier = &qualifier
	})
	if err != nil {
		return err
	}
	if len(plan.Changes) == 0 {
		_, err := fmt.Fprintln(output, "-- No schema changes.")
		return err
	}

	statements := make([]string, 0, len(plan.Changes))
	for _, change := range plan.Changes {
		statements = append(statements, change.Cmd)
	}
	return writeSQL(output, statements)
}

func openScratch(dialect string, dsn string) (*sql.DB, migrate.Driver, error) {
	driverName, open := "sqlite", atlassqlite.Open
	if dialect == config.DriverMySQL {
		cfg, err := mysql.ParseDSN(dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("parse GO_TEMPLATE_DIFF_DSN: %w", err)
		}
		if cfg.DBName == "" {
			return nil, nil, fmt.Errorf("GO_TEMPLATE_DIFF_DSN must name an empty MySQL scratch database")
		}
		driverName, open = "mysql", atlasmysql.Open
	} else {
		dsn = ":memory:"
	}

	pool, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, nil, err
	}
	if dialect == config.DriverSQLite {
		pool.SetMaxOpenConns(1)
	}
	driver, err := open(pool)
	if err != nil {
		return nil, nil, errors.Join(err, pool.Close())
	}
	return pool, driver, nil
}

func replay(ctx context.Context, db *sql.DB, dialect string) error {
	provider, err := goose.NewProvider(
		gooseDialect(dialect),
		db,
		migrationFiles(dialect),
		goose.WithDisableGlobalRegistry(true),
		goose.WithDisableVersioning(true),
	)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
