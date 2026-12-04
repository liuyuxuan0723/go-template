package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/liuyuxuan0723/go-template/internal/config"
	"github.com/liuyuxuan0723/go-template/internal/entity"
)

type schemaLog struct {
	logger.Interface
	statements []string
}

func (l *schemaLog) Trace(_ context.Context, _ time.Time, statement func() (string, int64), err error) {
	if err == nil {
		query, _ := statement()
		l.statements = append(l.statements, query)
	}
}

func writeSchema(output io.Writer, dialect string) error {
	statements, err := schemaStatements(dialect)
	if err != nil {
		return err
	}
	return writeSQL(output, statements)
}

func schemaStatements(dialect string) (_ []string, err error) {
	driver := sqlite.New(sqlite.Config{DriverName: "sqlite", DSN: ":memory:"})
	if dialect == config.DriverMySQL {
		driver = mysql.New(mysql.Config{
			DSN:                       "gorm@tcp(127.0.0.1:3306)/schema",
			SkipInitializeWithVersion: true,
		})
	}

	collector := &schemaLog{Interface: logger.Discard}
	db, err := gorm.Open(driver, &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
		Logger:               collector,
	})
	if err != nil {
		return nil, fmt.Errorf("prepare %s schema: %w", dialect, err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, pool.Close()) }()

	if dialect == config.DriverMySQL {
		db = db.Set("gorm:table_options", " ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin")
	}
	if err := db.Migrator().CreateTable(entity.Models()...); err != nil {
		return nil, fmt.Errorf("generate %s schema: %w", dialect, err)
	}
	return collector.statements, nil
}

func writeSQL(output io.Writer, statements []string) error {
	for _, statement := range statements {
		if _, err := fmt.Fprintln(output, statement+";"); err != nil {
			return err
		}
	}
	return nil
}
