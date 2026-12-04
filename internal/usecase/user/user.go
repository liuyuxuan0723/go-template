package user

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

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
	store repo.UserInterface
}

func New(store repo.UserInterface) *Service {
	return &Service{store: store}
}

func (uc *Service) Register(ctx context.Context, input Profile) (entity.User, error) {
	record, err := validateProfile(input)
	if err != nil {
		return entity.User{}, err
	}
	record.Status = entity.UserActive
	return uc.store.Create(ctx, record)
}

func (uc *Service) Get(ctx context.Context, id int64) (entity.User, error) {
	if err := validateID(id); err != nil {
		return entity.User{}, err
	}
	return uc.store.Get(ctx, id)
}

func (uc *Service) Find(ctx context.Context, input repo.UserQuery) (repo.Page[entity.User], error) {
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

func (uc *Service) UpdateProfile(ctx context.Context, id int64, input Profile) (entity.User, error) {
	if err := validateID(id); err != nil {
		return entity.User{}, err
	}
	record, err := validateProfile(input)
	if err != nil {
		return entity.User{}, err
	}
	return uc.store.Update(ctx, id, record)
}

func (uc *Service) SetStatus(ctx context.Context, id int64, status entity.UserStatus) (entity.User, error) {
	if err := validateID(id); err != nil {
		return entity.User{}, err
	}
	if err := validateStatus(status); err != nil {
		return entity.User{}, err
	}
	return uc.store.SetStatus(ctx, id, status)
}

func (uc *Service) Remove(ctx context.Context, id int64) error {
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
