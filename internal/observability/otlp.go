package observability

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/liuyuxuan0723/go-template/internal/config"
)

const (
	exportTimeout   = 5 * time.Second
	shutdownTimeout = 5 * time.Second
)

func NewTracer(cfg config.Telemetry) (trace.Tracer, func(), error) {
	res := resource.NewSchemaless(attribute.String("service.name", cfg.ServiceName))
	opts := []sdktrace.TracerProviderOption{
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(cfg.TraceSampleRatio))),
	}

	if cfg.TraceEndpoint != "" {
		ctx, cancel := context.WithTimeout(context.Background(), exportTimeout)
		defer cancel()

		exporter, err := otlptracehttp.New(ctx,
			otlptracehttp.WithEndpointURL(cfg.TraceEndpoint),
			otlptracehttp.WithTimeout(exportTimeout),
		)
		if err != nil {
			return nil, nil, fmt.Errorf("initialize OTLP trace exporter: %w", err)
		}
		opts = append(opts, sdktrace.WithBatcher(exporter))
	}

	provider := sdktrace.NewTracerProvider(opts...)
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := provider.Shutdown(ctx); err != nil {
			log.Error().Err(err).Msg("shut down tracer")
		}
	}

	return provider.Tracer("go-template"), cleanup, nil
}
