package repo

import (
	"context"
	"fmt"
	"math"

	"github.com/liuyuxuan0723/go-template/internal/entity"
	apperrors "github.com/liuyuxuan0723/go-template/internal/errors"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

var _ UserInterface = FakeUserRepo{}

// Interface provides the common persistence operations for primary-keyed records.
type Interface[T any, ID comparable] interface {
	Create(ctx context.Context, record T) (T, error)
	Get(ctx context.Context, id ID) (T, error)
	Update(ctx context.Context, id ID, record T) (T, error)
	Delete(ctx context.Context, id ID) error
}

type UserInterface interface {
	Interface[entity.User, int64]
	Find(ctx context.Context, condition UserQuery) (Page[entity.User], error)
	SetStatus(ctx context.Context, id int64, status entity.UserStatus) (entity.User, error)
}

type UserQuery struct {
	Name   string
	Email  string
	Status entity.UserStatus
	Page   PageParams
}

type PageParams struct {
	Number int
	Size   int
}

type Page[T any] struct {
	Items  []T   `json:"items"`
	Number int   `json:"page"`
	Size   int   `json:"page_size"`
	Total  int64 `json:"total"`
}

// FakeRepo implements the common persistence operations with test-provided functions.
type FakeRepo[T any, ID comparable] struct {
	CreateFn func(context.Context, T) (T, error)
	GetFn    func(context.Context, ID) (T, error)
	UpdateFn func(context.Context, ID, T) (T, error)
	DeleteFn func(context.Context, ID) error
}

// FakeUserRepo extends the common fake with User-specific persistence operations.
type FakeUserRepo struct {
	FakeRepo[entity.User, int64]

	FindFn      func(context.Context, UserQuery) (Page[entity.User], error)
	SetStatusFn func(context.Context, int64, entity.UserStatus) (entity.User, error)
}

// Normalize resolves zero values to defaults and validates the SQL offset.
func (p PageParams) Normalize() (PageParams, error) {
	if p.Number == 0 {
		p.Number = 1
	}
	if p.Size == 0 {
		p.Size = DefaultPageSize
	}
	switch {
	case p.Number < 1:
		return PageParams{}, fmt.Errorf("%w: page must be positive", apperrors.ErrInvalidInput)
	case p.Size < 1 || p.Size > MaxPageSize:
		return PageParams{}, fmt.Errorf("%w: page_size must be between 1 and %d", apperrors.ErrInvalidInput, MaxPageSize)
	case p.Number-1 > math.MaxInt/p.Size:
		return PageParams{}, fmt.Errorf("%w: page offset is too large", apperrors.ErrInvalidInput)
	}
	return p, nil
}

// Offset returns the SQL offset for a normalized page.
func (p PageParams) Offset() int {
	return (p.Number - 1) * p.Size
}

func (f FakeRepo[T, ID]) Create(ctx context.Context, record T) (T, error) {
	return f.CreateFn(ctx, record)
}

func (f FakeRepo[T, ID]) Get(ctx context.Context, id ID) (T, error) {
	return f.GetFn(ctx, id)
}

func (f FakeRepo[T, ID]) Update(ctx context.Context, id ID, record T) (T, error) {
	return f.UpdateFn(ctx, id, record)
}

func (f FakeRepo[T, ID]) Delete(ctx context.Context, id ID) error {
	return f.DeleteFn(ctx, id)
}

func (f FakeUserRepo) Find(ctx context.Context, condition UserQuery) (Page[entity.User], error) {
	return f.FindFn(ctx, condition)
}

func (f FakeUserRepo) SetStatus(ctx context.Context, id int64, status entity.UserStatus) (entity.User, error) {
	return f.SetStatusFn(ctx, id, status)
}
