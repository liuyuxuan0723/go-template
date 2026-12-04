package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/viper"
)

const (
	DriverSQLite = "sqlite"
	DriverMySQL  = "mysql"
)

type Settings struct {
	HTTP     HTTP     `mapstructure:"http"`
	Database Database `mapstructure:"database"`
	Log      Log      `mapstructure:"log"`
}

type HTTP struct {
	Address           string        `mapstructure:"address"`
	ReadHeaderTimeout time.Duration `mapstructure:"read_header_timeout"`
	ReadTimeout       time.Duration `mapstructure:"read_timeout"`
	WriteTimeout      time.Duration `mapstructure:"write_timeout"`
	IdleTimeout       time.Duration `mapstructure:"idle_timeout"`
	ShutdownTimeout   time.Duration `mapstructure:"shutdown_timeout"`
}

type Database struct {
	Driver string `mapstructure:"driver"`
	DSN    string `mapstructure:"dsn"`
}

type Log struct {
	Level string `mapstructure:"level"`
}

func Init(path string) (Settings, error) {
	cfg, err := Load(path)
	if err != nil {
		return Settings{}, err
	}
	if err := InitLogger(cfg.Log); err != nil {
		return Settings{}, err
	}
	return cfg, nil
}

func Load(path string) (Settings, error) {
	settings := viper.New()
	settings.SetConfigFile(path)
	settings.SetConfigType("yaml")
	settings.SetEnvPrefix("GO_TEMPLATE")
	settings.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	settings.AutomaticEnv()

	// Register keys so UnmarshalExact also reads environment-only overrides.
	settings.SetDefault("http.address", ":8080")
	settings.SetDefault("http.read_header_timeout", 5*time.Second)
	settings.SetDefault("http.read_timeout", 10*time.Second)
	settings.SetDefault("http.write_timeout", 15*time.Second)
	settings.SetDefault("http.idle_timeout", 60*time.Second)
	settings.SetDefault("http.shutdown_timeout", 10*time.Second)

	settings.SetDefault("database.driver", DriverSQLite)
	settings.SetDefault("database.dsn", "file:go-template.db?_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)")

	settings.SetDefault("log.level", "info")

	if err := settings.ReadInConfig(); err != nil {
		return Settings{}, fmt.Errorf("read config %q: %w", path, err)
	}

	var cfg Settings
	if err := settings.UnmarshalExact(&cfg); err != nil {
		return Settings{}, fmt.Errorf("decode config %q: %w", path, err)
	}

	if err := cfg.validate(); err != nil {
		return Settings{}, err
	}
	return cfg, nil
}

func InitLogger(options Log) error {
	level, err := zerolog.ParseLevel(options.Level)
	if err != nil {
		return fmt.Errorf("parse log.level: %w", err)
	}
	log.Logger = zerolog.New(os.Stderr).Level(level).With().Timestamp().Logger()
	return nil
}

func (cfg Settings) validate() error {
	if strings.TrimSpace(cfg.HTTP.Address) == "" {
		return fmt.Errorf("http.address is required")
	}

	http := cfg.HTTP
	if http.ReadHeaderTimeout <= 0 || http.ReadTimeout <= 0 || http.WriteTimeout <= 0 ||
		http.IdleTimeout <= 0 || http.ShutdownTimeout <= 0 {
		return fmt.Errorf("HTTP timeouts must be positive")
	}

	switch cfg.Database.Driver {
	case DriverSQLite, DriverMySQL:
	default:
		return fmt.Errorf("unsupported database driver %q", cfg.Database.Driver)
	}
	if strings.TrimSpace(cfg.Database.DSN) == "" {
		return fmt.Errorf("database.dsn is required")
	}
	return nil
}
