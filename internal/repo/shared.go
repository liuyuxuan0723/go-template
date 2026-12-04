package repo

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/liuyuxuan0723/go-template/internal/entity/gen"
)

func transaction(ctx context.Context, query *gen.Query, run func(*gen.Query) error, opts ...*sql.TxOptions) error {
	return gen.Use(query.UnderlyingDB().WithContext(ctx)).Transaction(run, opts...)
}

func finishSpan(span trace.Span, err *error) {
	if value := recover(); value != nil {
		span.SetStatus(codes.Error, "panic")
		span.End()
		panic(value)
	}

	if *err != nil {
		span.SetStatus(codes.Error, "repository operation failed")
	}
	span.End()
}
