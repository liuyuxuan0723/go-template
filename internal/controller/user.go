package controller

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"github.com/liuyuxuan0723/go-template/internal/controller/dto"
	"github.com/liuyuxuan0723/go-template/internal/entity"
	apperrors "github.com/liuyuxuan0723/go-template/internal/errors"
	"github.com/liuyuxuan0723/go-template/internal/repo"
	"github.com/liuyuxuan0723/go-template/internal/usecase/user"
)

type User struct {
	service user.Interface
}

func NewUser(service user.Interface) *User {
	return &User{service: service}
}

// Create godoc
// @Summary Register a user
// @Tags users
// @Accept json
// @Produce json
// @Param user body dto.UserRequest true "User profile"
// @Success 201 {object} Response[dto.UserResponse]
// @Header 201 {string} Location "New user URL"
// @Failure 400 {object} Response[any]
// @Failure 409 {object} Response[any]
// @Failure 413 {object} Response[any]
// @Failure 500 {object} Response[any]
// @Router /users [post]
func (h *User) Create(c *gin.Context) {
	input, err := parseJSON[dto.UserRequest](c)
	if err != nil {
		writeError(c, err)
		return
	}

	record, err := h.service.Register(c.Request.Context(), user.Profile(input))
	if err != nil {
		writeError(c, err)
		return
	}

	c.Header("Location", fmt.Sprintf("%s%s/%d", apiPrefix, usersPath, record.ID))
	success(c, http.StatusCreated, userResponse(record))
}

// Get godoc
// @Summary Get a user by ID
// @Tags users
// @Produce json
// @Param id path int true "User ID" minimum(1)
// @Success 200 {object} Response[dto.UserResponse]
// @Failure 400 {object} Response[any]
// @Failure 404 {object} Response[any]
// @Failure 500 {object} Response[any]
// @Router /users/{id} [get]
func (h *User) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}

	record, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	success(c, http.StatusOK, userResponse(record))
}

// Find godoc
// @Summary Find users by ascending ID
// @Tags users
// @Produce json
// @Param name query string false "Exact name"
// @Param email query string false "Exact email"
// @Param status query string false "User status" Enums(active,suspended)
// @Param page query int false "Page number" default(1) minimum(1)
// @Param page_size query int false "Results per page" default(20) minimum(1) maximum(100)
// @Success 200 {object} Response[repo.Page[dto.UserResponse]]
// @Failure 400 {object} Response[any]
// @Failure 500 {object} Response[any]
// @Router /users [get]
func (h *User) Find(c *gin.Context) {
	query, err := parseUserQuery(c)
	if err != nil {
		writeError(c, err)
		return
	}

	page, err := h.service.Find(c.Request.Context(), query)
	if err != nil {
		writeError(c, err)
		return
	}

	items := make([]dto.UserResponse, 0, len(page.Items))
	for _, record := range page.Items {
		items = append(items, userResponse(record))
	}

	success(c, http.StatusOK, repo.Page[dto.UserResponse]{
		Items:  items,
		Number: page.Number,
		Size:   page.Size,
		Total:  page.Total,
	})
}

// Update godoc
// @Summary Replace a user's profile
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID" minimum(1)
// @Param user body dto.UserRequest true "User profile"
// @Success 200 {object} Response[dto.UserResponse]
// @Failure 400 {object} Response[any]
// @Failure 404 {object} Response[any]
// @Failure 409 {object} Response[any]
// @Failure 413 {object} Response[any]
// @Failure 500 {object} Response[any]
// @Router /users/{id} [put]
func (h *User) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}
	input, err := parseJSON[dto.UserRequest](c)
	if err != nil {
		writeError(c, err)
		return
	}

	record, err := h.service.UpdateProfile(c.Request.Context(), id, user.Profile(input))
	if err != nil {
		writeError(c, err)
		return
	}
	success(c, http.StatusOK, userResponse(record))
}

// SetStatus godoc
// @Summary Suspend or reactivate a user
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID" minimum(1)
// @Param status body dto.StatusRequest true "Target status"
// @Success 200 {object} Response[dto.UserResponse]
// @Failure 400 {object} Response[any]
// @Failure 404 {object} Response[any]
// @Failure 413 {object} Response[any]
// @Failure 500 {object} Response[any]
// @Router /users/{id}/status [patch]
func (h *User) SetStatus(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}

	input, err := parseJSON[dto.StatusRequest](c)
	if err != nil {
		writeError(c, err)
		return
	}

	record, err := h.service.SetStatus(c.Request.Context(), id, entity.UserStatus(input.Status))
	if err != nil {
		writeError(c, err)
		return
	}
	success(c, http.StatusOK, userResponse(record))
}

// Delete godoc
// @Summary Delete a user
// @Tags users
// @Produce json
// @Param id path int true "User ID" minimum(1)
// @Success 204 "Deleted"
// @Failure 400 {object} Response[any]
// @Failure 404 {object} Response[any]
// @Failure 500 {object} Response[any]
// @Router /users/{id} [delete]
func (h *User) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		writeError(c, err)
		return
	}

	if err := h.service.Remove(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseUserQuery(c *gin.Context) (repo.UserQuery, error) {
	params, err := url.ParseQuery(c.Request.URL.RawQuery)
	if err != nil {
		return repo.UserQuery{}, fmt.Errorf("%w: invalid query string", apperrors.ErrInvalidInput)
	}
	page, err := parsePage(params)
	if err != nil {
		return repo.UserQuery{}, err
	}
	name, err := parseQuery(params, "name")
	if err != nil {
		return repo.UserQuery{}, err
	}
	email, err := parseQuery(params, "email")
	if err != nil {
		return repo.UserQuery{}, err
	}
	status, err := parseQuery(params, "status")
	if err != nil {
		return repo.UserQuery{}, err
	}
	return repo.UserQuery{Name: name, Email: email, Status: entity.UserStatus(status), Page: page}, nil
}

func userResponse(record entity.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        record.ID,
		Name:      record.Name,
		Email:     record.Email,
		Status:    string(record.Status),
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
	}
}
