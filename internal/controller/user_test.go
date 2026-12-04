package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/liuyuxuan0723/go-template/internal/controller/dto"
	"github.com/liuyuxuan0723/go-template/internal/entity"
	"github.com/liuyuxuan0723/go-template/internal/usecase/user"
)

func TestCreateUser(t *testing.T) {
	fake := user.FakeUser{
		RegisterFn: func(_ context.Context, input user.Profile) (entity.User, error) {
			if input.Name != "Alice" || input.Email != "alice@example.com" {
				t.Fatalf("unexpected profile: %+v", input)
			}
			return entity.User{ID: 7, Name: input.Name, Email: input.Email, Status: entity.UserActive}, nil
		},
	}
	router := NewHandler(NewUser(fake)).Router()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/users",
		strings.NewReader(`{"name":"Alice","email":"alice@example.com"}`))
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated || recorder.Header().Get("Location") != "/api/v1/users/7" {
		t.Fatalf("unexpected response: %d %s", recorder.Code, recorder.Body)
	}

	var response Response[dto.UserResponse]
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Code != "ok" || response.Data == nil || response.Data.ID != 7 || response.Data.Status != "active" {
		t.Fatalf("unexpected response: %+v", response)
	}
}
