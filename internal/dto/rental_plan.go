package dto

import "time"

type CreateRentalPlanRequest struct {
	PlatformID   int64 `json:"platform_id" binding:"required,gt=0" example:"1"`
	DurationDays int   `json:"duration_days" binding:"required,oneof=7 30 365" example:"7"`
	Price        int64 `json:"price" binding:"required,gt=0" example:"10000"`
}

type RentalPlanResponse struct {
	ID           int64                   `json:"id" example:"1"`
	Platform     ConsolePlatformResponse `json:"platform"`
	Name         string                  `json:"name" example:"Sample Customer"`
	DurationDays int                     `json:"duration_days" example:"7"`
	Price        int64                   `json:"price" example:"10000"`
	IsActive     bool                    `json:"is_active" example:"false"`
	CreatedAt    time.Time               `json:"created_at"`
	UpdatedAt    time.Time               `json:"updated_at"`
}

type UpdateRentalPlanPriceRequest struct {
	Price int64 `json:"price" binding:"required,gt=0" example:"10000"`
}

type UpdateRentalPlanStatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required" example:"false"`
}
