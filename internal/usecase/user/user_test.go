package user

import (
	"context"
	"errors"
	"testing"

	"github.com/liuyuxuan0723/go-template/internal/entity"
	apperrors "github.com/liuyuxuan0723/go-template/internal/errors"
	"github.com/liuyuxuan0723/go-template/internal/repo"
)

func TestRegister(t *testing.T) {
	service := New(repo.FakeUserRepo{
		FakeRepo: repo.FakeRepo[entity.User, int64]{
			CreateFn: func(_ context.Context, record entity.User) (entity.User, error) {
				if record.Name != "Alice" || record.Email != "alice@example.com" || record.Status != entity.UserActive {
					t.Fatalf("unexpected record: %+v", record)
				}
				record.ID = 7
				return record, nil
			},
		},
	})

	record, err := service.Register(t.Context(), Profile{Name: " Alice ", Email: "ALICE@example.com"})
	if err != nil || record.ID != 7 {
		t.Fatalf("Register() = %+v, %v", record, err)
	}

	_, err = service.Register(t.Context(), Profile{Name: "Alice", Email: "invalid"})
	if !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Fatalf("Register() error = %v, want ErrInvalidInput", err)
	}
}

func TestFindNormalizesQuery(t *testing.T) {
	service := New(repo.FakeUserRepo{
		FindFn: func(_ context.Context, query repo.UserQuery) (repo.Page[entity.User], error) {
			expected := repo.UserQuery{
				Name:   "Alice",
				Email:  "alice@example.com",
				Status: entity.UserSuspended,
				Page:   repo.PageParams{Number: 1, Size: repo.DefaultPageSize},
			}
			if query != expected {
				t.Fatalf("query = %+v, want %+v", query, expected)
			}
			return repo.Page[entity.User]{Total: 1}, nil
		},
	})

	page, err := service.Find(t.Context(), repo.UserQuery{
		Name: " Alice ", Email: "Alice@example.com", Status: entity.UserSuspended,
	})
	if err != nil || page.Total != 1 {
		t.Fatalf("Find() = %+v, %v", page, err)
	}
}

func TestSetStatus(t *testing.T) {
	service := New(repo.FakeUserRepo{
		SetStatusFn: func(_ context.Context, id int64, status entity.UserStatus) (entity.User, error) {
			if id != 7 || status != entity.UserSuspended {
				t.Fatalf("SetStatus() arguments = %d, %q", id, status)
			}
			return entity.User{ID: id, Status: status}, nil
		},
	})

	record, err := service.SetStatus(t.Context(), 7, entity.UserSuspended)
	if err != nil || record.Status != entity.UserSuspended {
		t.Fatalf("SetStatus() = %+v, %v", record, err)
	}

	_, err = service.SetStatus(t.Context(), 7, "unknown")
	if !errors.Is(err, apperrors.ErrInvalidInput) {
		t.Fatalf("SetStatus() error = %v, want ErrInvalidInput", err)
	}
}
