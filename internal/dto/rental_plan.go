package dto

import "time"

type CreateRentalPlanRequest struct {
	PlatformID   int64 `json:"platform_id" binding:"required,gt=0"`
	DurationDays int   `json:"duration_days" binding:"required,oneof=7 30 365"`
	Price        int64 `json:"price" binding:"required,gt=0"`
}

type RentalPlanResponse struct {
	ID           int64                   `json:"id"`
	Platform     ConsolePlatformResponse `json:"platform"`
	Name         string                  `json:"name"`
	DurationDays int                     `json:"duration_days"`
	Price        int64                   `json:"price"`
	IsActive     bool                    `json:"is_active"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`
}

type UpdateRentalPlanPriceRequest struct {
	Price int64 `json:"price" binding:"required,gt=0"`
}

type UpdateRentalPlanStatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}
