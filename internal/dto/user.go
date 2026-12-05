package dto

import "time"

type ProfileResponse struct {
	ID            int64     `json:"id" example:"1"`
	Name          string    `json:"name" example:"Sample Customer"`
	Email         string    `json:"email" example:"customer@example.test"`
	Role          string    `json:"role" example:"customer"`
	DepositAmount int64     `json:"deposit_amount" example:"50000"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
