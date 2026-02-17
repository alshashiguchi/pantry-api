package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name" validate:"required,min=2,max=100"`
	Email     string    `json:"email" validate:"required,email"`
	Password  string    `json:"-" validate:"required,min=6"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PantryItem struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name" validate:"required,min=1,max=200"`
	Description string    `json:"description" validate:"max=500"`
	Quantity    int       `json:"quantity" validate:"required,min=1"`
	Unit        string    `json:"unit" validate:"required,oneof=un kg g L ml"`
	ExpiresAt   time.Time `json:"expires_at" validate:"required"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateItemRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=200"`
	Description string `json:"description" validate:"max=500"`
	Quantity    int    `json:"quantity" validate:"required,min=1"`
	Unit        string `json:"unit" validate:"required,oneof=un kg g L ml"`
	ExpiresAt   string `json:"expires_at" validate:"required"` // formato: "2025-12-31"
}

type UpdateItemRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=200"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=500"`
	Quantity    *int    `json:"quantity,omitempty" validate:"omitempty,min=1"`
	Unit        *string `json:"unit,omitempty" validate:"omitempty,oneof=un kg g L ml"`
	ExpiresAt   *string `json:"expires_at,omitempty"`
}

type ExpiryNotification struct {
	Item     PantryItem `json:"item"`
	DaysLeft int        `json:"days_left"`
	Message  string     `json:"message"`
}

type APIError struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Detail  string `json:"detail,omitempty"`
}
