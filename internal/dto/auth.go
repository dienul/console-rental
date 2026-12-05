package dto

import "time"

type RegisterRequest struct {
	Name     string `json:"name" binding:"required,min=3,max=100" example:"Sample Customer"`
	Email    string `json:"email" binding:"required,email,max=255" example:"customer@example.test"`
	Password string `json:"password" binding:"required,min=8" format:"password"`
}

type UserResponse struct {
	ID            int64     `json:"id" example:"1"`
	Name          string    `json:"name" example:"Sample Customer"`
	Email         string    `json:"email" example:"customer@example.test"`
	Role          string    `json:"role" example:"customer"`
	DepositAmount int64     `json:"deposit_amount" example:"50000"`
	CreatedAt     time.Time `json:"created_at"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email,max=255" example:"customer@example.test"`
	Password string `json:"password" binding:"required" format:"password"`
}

type LoginUserResponse struct {
	ID    int64  `json:"id" example:"1"`
	Name  string `json:"name" example:"Sample Customer"`
	Email string `json:"email" example:"customer@example.test"`
	Role  string `json:"role" example:"customer"`
}

type LoginResponse struct {
	AccessToken string            `json:"access_token" example:"<JWT from successful login>"`
	TokenType   string            `json:"token_type" example:"Bearer"`
	ExpiresIn   int64             `json:"expires_in" example:"86400"`
	User        LoginUserResponse `json:"user"`
}
