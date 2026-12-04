package config

import (
	"fmt"
	"math"
	"net/url"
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
	HTTP      HTTP      `mapstructure:"http"`
	Database  Database  `mapstructure:"database"`
	Log       Log       `mapstructure:"log"`
	Metrics   Metrics   `mapstructure:"metrics"`
	Telemetry Telemetry `mapstructure:"telemetry"`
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

type Metrics struct {
	Port int `mapstructure:"port"`
}

type Telemetry struct {
	ServiceName        string        `mapstructure:"service_name"`
	TraceEndpoint      string        `mapstructure:"trace_endpoint"`
	TraceSampleRatio   float64       `mapstructure:"trace_sample_ratio"`
	TraceExportTimeout time.Duration `mapstructure:"trace_export_timeout"`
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

	settings.SetDefault("metrics.port", 9464)

	settings.SetDefault("telemetry.service_name", "go-template")
	settings.SetDefault("telemetry.trace_endpoint", "")
	settings.SetDefault("telemetry.trace_sample_ratio", 1.0)
	settings.SetDefault("telemetry.trace_export_timeout", 5*time.Second)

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
	if cfg.Metrics.Port < 1 || cfg.Metrics.Port > 65535 {
		return fmt.Errorf("metrics.port must be between 1 and 65535")
	}

	if cfg.Telemetry.TraceExportTimeout <= 0 {
		return fmt.Errorf("telemetry.trace_export_timeout must be positive")
	}
	if strings.TrimSpace(cfg.Telemetry.ServiceName) == "" {
		return fmt.Errorf("telemetry.service_name is required")
	}

	ratio := cfg.Telemetry.TraceSampleRatio
	if math.IsNaN(ratio) || ratio < 0 || ratio > 1 {
		return fmt.Errorf("telemetry.trace_sample_ratio must be between 0 and 1")
	}
	if cfg.Telemetry.TraceEndpoint != "" {
		endpoint, err := url.Parse(cfg.Telemetry.TraceEndpoint)
		if err != nil || (endpoint.Scheme != "http" && endpoint.Scheme != "https") ||
			endpoint.Hostname() == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
			return fmt.Errorf("telemetry.trace_endpoint must be an HTTP or HTTPS URL without credentials, query, or fragment")
		}
	}

	return nil
}
