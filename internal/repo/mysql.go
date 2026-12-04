package repo

import (
	"fmt"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlog "gorm.io/gorm/logger"

	"github.com/liuyuxuan0723/go-template/internal/config"
)

func Open(cfg config.Database) (*gorm.DB, func(), error) {
	var driver gorm.Dialector
	switch cfg.Driver {
	case config.DriverMySQL:
		driver = mysql.Open(cfg.DSN)
	case config.DriverSQLite:
		driver = sqlite.New(sqlite.Config{DriverName: "sqlite", DSN: cfg.DSN})
	default:
		return nil, nil, fmt.Errorf("unsupported database driver %q", cfg.Driver)
	}

	db, err := gorm.Open(driver, &gorm.Config{
		TranslateError: true,
		Logger:         gormlog.Discard,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("open %s database: %w", cfg.Driver, err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("get %s database pool: %w", cfg.Driver, err)
	}
	if cfg.Driver == config.DriverSQLite {
		pool.SetMaxOpenConns(1)
	}

	cleanup := func() {
		if err := pool.Close(); err != nil {
			log.Error().Err(err).Msg("close database")
		}
	}
	return db, cleanup, nil
}
