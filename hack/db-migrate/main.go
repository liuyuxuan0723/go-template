package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/pressly/goose/v3"
	"github.com/rs/zerolog/log"

	"github.com/liuyuxuan0723/go-template/internal/config"
	"github.com/liuyuxuan0723/go-template/internal/repo"
)

const migrationsDir = "internal/entity/dal"

type options struct {
	configPath string
	dialect    string
	apply      bool
	schema     bool
	diff       bool
}

func main() {
	var flags options
	flag.StringVar(&flags.configPath, "config", "config.yaml", "path to the YAML configuration file")
	flag.StringVar(&flags.dialect, "dialect", "", "SQL export dialect: sqlite or mysql")
	flag.BoolVar(&flags.apply, "apply", false, "apply pending versioned migrations")
	flag.BoolVar(&flags.schema, "schema", false, "export a fresh schema from the current GORM models")
	flag.BoolVar(&flags.diff, "diff", false, "export SQL from versioned migrations to the current model schema")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, flags, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, flags options, output io.Writer) error {
	if flags.apply && (flags.schema || flags.diff || flags.dialect != "") {
		return fmt.Errorf("--apply uses the database settings from --config")
	}
	if flags.diff && flags.schema {
		return fmt.Errorf("--diff and --schema are separate SQL export modes")
	}
	if flags.dialect == "" {
		cfg, err := config.Load(flags.configPath)
		if err != nil {
			return err
		}
		if flags.apply {
			return apply(ctx, cfg)
		}
		flags.dialect = cfg.Database.Driver
	}
	if flags.dialect != config.DriverSQLite && flags.dialect != config.DriverMySQL {
		return fmt.Errorf("unsupported SQL dialect %q", flags.dialect)
	}
	if flags.schema {
		return writeSchema(output, flags.dialect)
	}
	if flags.diff {
		return writeDiff(ctx, output, flags.dialect, os.Getenv("GO_TEMPLATE_DIFF_DSN"))
	}

	return writeMigrations(output, migrationFiles(flags.dialect))
}

func apply(ctx context.Context, cfg config.Settings) error {
	if err := config.InitLogger(cfg.Log); err != nil {
		return err
	}
	db, cleanup, err := repo.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer cleanup()
	pool, err := db.DB()
	if err != nil {
		return err
	}

	provider, err := goose.NewProvider(
		gooseDialect(cfg.Database.Driver),
		pool,
		migrationFiles(cfg.Database.Driver),
		goose.WithDisableGlobalRegistry(true),
	)
	if err != nil {
		return err
	}
	applied, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply %s migrations: %w", cfg.Database.Driver, err)
	}
	for _, result := range applied {
		log.Info().Int64("version", result.Source.Version).Str("path", result.Source.Path).Msg("migration applied")
	}
	return nil
}

func writeMigrations(output io.Writer, files fs.FS) error {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || filepath.Ext(name) != ".sql" {
			continue
		}

		content, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(output, "-- %s\n%s\n", name, content); err != nil {
			return err
		}
	}
	return nil
}

func migrationFiles(dialect string) fs.FS {
	return os.DirFS(filepath.Join(migrationsDir, dialect))
}

func gooseDialect(dialect string) goose.Dialect {
	if dialect == config.DriverMySQL {
		return goose.DialectMySQL
	}
	return goose.DialectSQLite3
}
