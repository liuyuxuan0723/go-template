//go:build wireinject

package app

import (
	"github.com/google/wire"

	"github.com/liuyuxuan0723/go-template/internal/config"
	"github.com/liuyuxuan0723/go-template/internal/controller"
	"github.com/liuyuxuan0723/go-template/internal/observability"
	"github.com/liuyuxuan0723/go-template/internal/repo"
	"github.com/liuyuxuan0723/go-template/internal/usecase"
)

func InitializeServer(configPath string) (*Server, func(), error) {
	wire.Build(
		config.Init,
		wire.FieldsOf(new(config.Settings), "HTTP", "Database", "Metrics", "Telemetry"),

		observability.NewTracer,
		observability.NewPrometheus,

		repo.ProviderSet,
		usecase.ProviderSet,

		controller.NewUser,
		controller.NewInstrumentedHandler,

		NewServer,
	)
	return nil, nil, nil
}
