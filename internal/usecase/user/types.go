package user

import (
	"context"

	"github.com/liuyuxuan0723/go-template/internal/entity"
	"github.com/liuyuxuan0723/go-template/internal/repo"
)

var _ Interface = FakeUser{}

type Interface interface {
	Register(ctx context.Context, input Profile) (entity.User, error)
	Get(ctx context.Context, id int64) (entity.User, error)
	Find(ctx context.Context, input repo.UserQuery) (repo.Page[entity.User], error)
	UpdateProfile(ctx context.Context, id int64, input Profile) (entity.User, error)
	SetStatus(ctx context.Context, id int64, status entity.UserStatus) (entity.User, error)
	Remove(ctx context.Context, id int64) error
}

type Profile struct {
	Name  string
	Email string
}

// FakeUser provides test-controlled implementations of the User service.
type FakeUser struct {
	RegisterFn      func(context.Context, Profile) (entity.User, error)
	GetFn           func(context.Context, int64) (entity.User, error)
	FindFn          func(context.Context, repo.UserQuery) (repo.Page[entity.User], error)
	UpdateProfileFn func(context.Context, int64, Profile) (entity.User, error)
	SetStatusFn     func(context.Context, int64, entity.UserStatus) (entity.User, error)
	RemoveFn        func(context.Context, int64) error
}

func (f FakeUser) Register(ctx context.Context, input Profile) (entity.User, error) {
	return f.RegisterFn(ctx, input)
}

func (f FakeUser) Get(ctx context.Context, id int64) (entity.User, error) {
	return f.GetFn(ctx, id)
}

func (f FakeUser) Find(ctx context.Context, input repo.UserQuery) (repo.Page[entity.User], error) {
	return f.FindFn(ctx, input)
}

func (f FakeUser) UpdateProfile(ctx context.Context, id int64, input Profile) (entity.User, error) {
	return f.UpdateProfileFn(ctx, id, input)
}

func (f FakeUser) SetStatus(ctx context.Context, id int64, status entity.UserStatus) (entity.User, error) {
	return f.SetStatusFn(ctx, id, status)
}

func (f FakeUser) Remove(ctx context.Context, id int64) error {
	return f.RemoveFn(ctx, id)
}
