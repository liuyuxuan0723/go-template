package dto

import "time"

type UserRequest struct {
	Name  string `json:"name" binding:"required" example:"Alice"`
	Email string `json:"email" binding:"required" example:"alice@example.com"`
}

type StatusRequest struct {
	Status string `json:"status" binding:"required" enums:"active,suspended" example:"suspended"`
}

type UserResponse struct {
	ID        int64     `json:"id" example:"1"`
	Name      string    `json:"name" example:"Alice"`
	Email     string    `json:"email" example:"alice@example.com"`
	Status    string    `json:"status" enums:"active,suspended" example:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
