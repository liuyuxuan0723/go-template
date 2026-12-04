package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/liuyuxuan0723/go-template/internal/entity"
	apperrors "github.com/liuyuxuan0723/go-template/internal/errors"
	"github.com/liuyuxuan0723/go-template/internal/repo"
)

const (
	maxNameLength  = 100
	maxEmailLength = 254
)

var _ Interface = (*Service)(nil)

type Service struct {
	store  repo.UserInterface
	tracer trace.Tracer
}

type operation struct {
	span    trace.Span
	name    string
	started time.Time
}

func New(store repo.UserInterface) *Service {
	return NewInstrumented(store, noop.Tracer{})
}

func NewInstrumented(store repo.UserInterface, tracer trace.Tracer) *Service {
	return &Service{store: store, tracer: tracer}
}

func (uc *Service) Register(ctx context.Context, input Profile) (_ entity.User, err error) {
	ctx, op := uc.startOperation(ctx, "Register")
	defer op.finish(&err)

	record, err := validateProfile(input)
	if err != nil {
		return entity.User{}, err
	}
	record.Status = entity.UserActive
	return uc.store.Create(ctx, record)
}

func (uc *Service) Get(ctx context.Context, id int64) (_ entity.User, err error) {
	ctx, op := uc.startOperation(ctx, "Get")
	defer op.finish(&err)

	if err := validateID(id); err != nil {
		return entity.User{}, err
	}
	return uc.store.Get(ctx, id)
}

func (uc *Service) Find(ctx context.Context, input repo.UserQuery) (_ repo.Page[entity.User], err error) {
	ctx, op := uc.startOperation(ctx, "Find")
	defer op.finish(&err)

	page, err := input.Page.Normalize()
	if err != nil {
		return repo.Page[entity.User]{}, err
	}
	if input.Status != "" {
		if err := validateStatus(input.Status); err != nil {
			return repo.Page[entity.User]{}, err
		}
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Email = normalizeEmail(input.Email)
	input.Page = page
	return uc.store.Find(ctx, input)
}

func (uc *Service) UpdateProfile(ctx context.Context, id int64, input Profile) (_ entity.User, err error) {
	ctx, op := uc.startOperation(ctx, "UpdateProfile")
	defer op.finish(&err)

	if err := validateID(id); err != nil {
		return entity.User{}, err
	}
	record, err := validateProfile(input)
	if err != nil {
		return entity.User{}, err
	}
	return uc.store.Update(ctx, id, record)
}

func (uc *Service) SetStatus(ctx context.Context, id int64, status entity.UserStatus) (_ entity.User, err error) {
	ctx, op := uc.startOperation(ctx, "SetStatus")
	defer op.finish(&err)

	if err := validateID(id); err != nil {
		return entity.User{}, err
	}
	if err := validateStatus(status); err != nil {
		return entity.User{}, err
	}
	return uc.store.SetStatus(ctx, id, status)
}

func (uc *Service) Remove(ctx context.Context, id int64) (err error) {
	ctx, op := uc.startOperation(ctx, "Remove")
	defer op.finish(&err)

	if err := validateID(id); err != nil {
		return err
	}
	return uc.store.Delete(ctx, id)
}

func validateID(id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", apperrors.ErrInvalidInput)
	}
	return nil
}

func validateStatus(status entity.UserStatus) error {
	if status != entity.UserActive && status != entity.UserSuspended {
		return fmt.Errorf("%w: status must be active or suspended", apperrors.ErrInvalidInput)
	}
	return nil
}

func validateProfile(input Profile) (entity.User, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return entity.User{}, fmt.Errorf("%w: name must contain 1 to %d characters", apperrors.ErrInvalidInput, maxNameLength)
	}
	email := normalizeEmail(input.Email)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > maxEmailLength {
		return entity.User{}, fmt.Errorf("%w: email must be a valid address of at most %d bytes", apperrors.ErrInvalidInput, maxEmailLength)
	}
	return entity.User{Name: name, Email: email}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (uc *Service) startOperation(ctx context.Context, name string) (context.Context, operation) {
	started := time.Now()
	ctx, span := uc.tracer.Start(ctx, "user."+name)
	return ctx, operation{span: span, name: name, started: started}
}

func (op operation) finish(err *error) {
	if value := recover(); value != nil {
		op.record("panic")
		panic(value)
	}

	op.record(outcome(*err))
}

func (op operation) record(result string) {
	operations.WithLabelValues(op.name, result).Inc()
	operationDuration.WithLabelValues(op.name, result).Observe(time.Since(op.started).Seconds())

	op.span.SetAttributes(attribute.String("outcome", result))
	switch result {
	case "canceled", "deadline_exceeded", "internal_error", "panic":
		op.span.SetStatus(codes.Error, result)
	}
	op.span.End()
}

func outcome(err error) string {
	switch {
	case err == nil:
		return "success"
	case errors.Is(err, apperrors.ErrInvalidInput):
		return "invalid_input"
	case errors.Is(err, apperrors.ErrNotFound):
		return "not_found"
	case errors.Is(err, apperrors.ErrConflict):
		return "conflict"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline_exceeded"
	default:
		return "internal_error"
	}
}
