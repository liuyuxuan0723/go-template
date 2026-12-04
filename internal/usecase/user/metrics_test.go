package user

import (
	"context"
	"errors"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/liuyuxuan0723/go-template/internal/entity"
	apperrors "github.com/liuyuxuan0723/go-template/internal/errors"
	"github.com/liuyuxuan0723/go-template/internal/repo"
)

func TestRegisterTelemetry(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	traces := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	t.Cleanup(func() {
		if err := traces.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})

	store := repo.FakeUserRepo{
		FakeRepo: repo.FakeRepo[entity.User, int64]{
			CreateFn: func(_ context.Context, record entity.User) (entity.User, error) {
				if record.Email == "taken@example.com" {
					return entity.User{}, apperrors.ErrConflict
				}
				return record, nil
			},
		},
	}
	tracer := traces.Tracer("test")
	service := NewInstrumented(store, tracer)
	initialCount, initialDuration := collectRegisterMetrics(t)

	ctx, parent := tracer.Start(t.Context(), "request")
	defer parent.End()

	if _, err := service.Register(ctx, Profile{Name: "Alice", Email: "alice@example.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Register(ctx, Profile{Name: "Alice", Email: "invalid"}); !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Fatalf("invalid Register() error = %v", err)
	}
	if _, err := service.Register(ctx, Profile{Name: "Alice", Email: "taken@example.com"}); !errors.Is(err, apperrors.ErrConflict) {
		t.Fatalf("conflicting Register() error = %v", err)
	}

	count, duration := collectRegisterMetrics(t)
	for _, result := range []string{"success", "invalid_input", "conflict"} {
		if count[result]-initialCount[result] != 1 || duration[result]-initialDuration[result] != 1 {
			t.Errorf("%s counter = %d, duration observations = %d, want 1 each",
				result, count[result]-initialCount[result], duration[result]-initialDuration[result])
		}
	}

	spans := recorder.Ended()
	if len(spans) != 3 {
		t.Fatalf("ended spans = %d, want 3", len(spans))
	}
	for _, span := range spans {
		if span.Name() != "user.Register" || !span.Parent().Equal(parent.SpanContext()) {
			t.Errorf("unexpected span %q with parent %v", span.Name(), span.Parent())
		}
	}
}

func collectRegisterMetrics(t *testing.T) (map[string]uint64, map[string]uint64) {
	t.Helper()

	families, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatal(err)
	}

	count := make(map[string]uint64)
	duration := make(map[string]uint64)
	for _, family := range families {
		name := family.GetName()
		if name != "go_template_user_operations_total" && name != "go_template_user_operation_duration_seconds" {
			continue
		}

		for _, instrument := range family.GetMetric() {
			var operation, outcome string
			for _, label := range instrument.GetLabel() {
				switch label.GetName() {
				case "operation":
					operation = label.GetValue()
				case "outcome":
					outcome = label.GetValue()
				}
			}
			if operation != "Register" {
				continue
			}

			switch name {
			case "go_template_user_operations_total":
				count[outcome] = uint64(instrument.GetCounter().GetValue())
			case "go_template_user_operation_duration_seconds":
				duration[outcome] = instrument.GetHistogram().GetSampleCount()
			}
		}
	}
	return count, duration
}
