package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	apperrors "github.com/liuyuxuan0723/go-template/internal/errors"
	"github.com/liuyuxuan0723/go-template/internal/repo"
)

const maxRequestBody = 16 << 10

type Response[T any] struct {
	Code    string `json:"code" example:"ok"`
	Message string `json:"message,omitempty"`
	Data    *T     `json:"data,omitempty"`
}

func health(c *gin.Context) {
	success(c, http.StatusOK, gin.H{"status": "ok"})
}

func success[T any](c *gin.Context, status int, data T) {
	c.JSON(status, Response[T]{Code: "ok", Data: &data})
}

func failure(c *gin.Context, status int, code string, message string) {
	c.JSON(status, Response[any]{Code: code, Message: message})
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, apperrors.ErrInvalidInput):
		failure(c, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, apperrors.ErrNotFound):
		failure(c, http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, apperrors.ErrConflict):
		failure(c, http.StatusConflict, "conflict", "resource already exists")
	case errors.Is(err, apperrors.ErrBodyTooLarge):
		failure(c, http.StatusRequestEntityTooLarge, "body_too_large", err.Error())
	default:
		_ = c.Error(err)
		failure(c, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

func parseJSON[T any](c *gin.Context) (T, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBody)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	var value *T
	if err := decoder.Decode(&value); err != nil {
		var empty T
		return empty, apperrors.FromBody(err)
	}
	if value == nil {
		var empty T
		return empty, apperrors.ErrMalformedBody
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		var empty T
		return empty, apperrors.FromBody(err)
	}
	return *value, nil
}

func parseID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%w: id must be a positive integer", apperrors.ErrInvalidInput)
	}
	return id, nil
}

func parsePage(query url.Values) (repo.PageParams, error) {
	number, err := parsePositiveQuery(query, "page")
	if err != nil {
		return repo.PageParams{}, err
	}
	size, err := parsePositiveQuery(query, "page_size")
	if err != nil {
		return repo.PageParams{}, err
	}
	return repo.PageParams{Number: number, Size: size}, nil
}

func parsePositiveQuery(query url.Values, name string) (int, error) {
	text, err := parseQuery(query, name)
	if err != nil {
		return 0, err
	}
	if !query.Has(name) {
		return 0, nil
	}
	value, err := strconv.Atoi(text)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%w: %s must be a positive integer", apperrors.ErrInvalidInput, name)
	}
	return value, nil
}

func parseQuery(query url.Values, name string) (string, error) {
	if len(query[name]) > 1 {
		return "", fmt.Errorf("%w: %s must be specified at most once", apperrors.ErrInvalidInput, name)
	}
	return query.Get(name), nil
}

func traceRequests(tracer trace.Tracer) gin.HandlerFunc {
	propagator := propagation.TraceContext{}
	return func(c *gin.Context) {
		route := c.FullPath()
		if !strings.HasPrefix(route, apiPrefix+"/") {
			c.Next()
			return
		}

		ctx := propagator.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))
		ctx, span := tracer.Start(ctx, c.Request.Method+" "+route,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				attribute.String("http.request.method", c.Request.Method),
				attribute.String("http.route", route),
			),
		)
		defer span.End()

		c.Request = c.Request.WithContext(ctx)
		if span.SpanContext().IsValid() {
			c.Header("X-Trace-ID", span.SpanContext().TraceID().String())
		}

		c.Next()

		status := c.Writer.Status()
		span.SetAttributes(attribute.Int("http.response.status_code", status))
		if status >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, http.StatusText(status))
		}
	}
}

func logRequests(c *gin.Context) {
	started := time.Now()
	c.Next()

	event := log.WithLevel(requestLogLevel(c.Writer.Status())).
		Str("method", c.Request.Method).
		Str("route", c.FullPath()).
		Int("status", c.Writer.Status()).
		Dur("duration", time.Since(started))
	if len(c.Errors) != 0 {
		event.Err(c.Errors.Last().Err)
	}
	withTrace(c, event).Msg("http request")
}

func recoverRequests() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		event := log.Error().Interface("panic", recovered).Bytes("stack", debug.Stack())
		withTrace(c, event).Msg("http handler panic")
		c.Abort()
		failure(c, http.StatusInternalServerError, "internal_error", "internal server error")
	})
}

func withTrace(c *gin.Context, event *zerolog.Event) *zerolog.Event {
	if span := trace.SpanContextFromContext(c.Request.Context()); span.IsValid() {
		event.Str("trace_id", span.TraceID().String()).Str("span_id", span.SpanID().String())
	}
	return event
}

func requestLogLevel(status int) zerolog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return zerolog.ErrorLevel
	case status >= http.StatusBadRequest:
		return zerolog.WarnLevel
	default:
		return zerolog.InfoLevel
	}
}
