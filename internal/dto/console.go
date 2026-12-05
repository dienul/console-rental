package dto

import "time"

type CreateConsoleRequest struct {
	PlatformID      int64  `json:"platform_id" binding:"required,gt=0" example:"1"`
	SerialNumber    string `json:"serial_number" binding:"required,max=100" example:"DEMO-001"`
	SecurityDeposit int64  `json:"security_deposit" binding:"required,gt=0" example:"20000"`
}

type ConsolePlatformResponse struct {
	ID       int64  `json:"id" example:"1"`
	Name     string `json:"name" example:"Sample Customer"`
	Category string `json:"category" example:"Xbox"`
}

type AdminConsoleResponse struct {
	ID              int64                   `json:"id" example:"1"`
	Platform        ConsolePlatformResponse `json:"platform"`
	SerialNumber    string                  `json:"serial_number" example:"DEMO-001"`
	Availability    bool                    `json:"availability" example:"true"`
	SecurityDeposit int64                   `json:"security_deposit" example:"20000"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

type UpdateConsoleRequest struct {
	SerialNumber    string `json:"serial_number" binding:"required,max=100" example:"DEMO-001"`
	SecurityDeposit int64  `json:"security_deposit" binding:"required,gt=0" example:"20000"`
}

type ListConsoleRequest struct {
	Search       string `form:"search" binding:"omitempty,max=150"`
	PlatformID   int64  `form:"platform_id" binding:"omitempty,gt=0"`
	Category     string `form:"category" binding:"omitempty,max=50"`
	Availability *bool  `form:"availability"`
	Page         int    `form:"page,default=1" binding:"min=1"`
	Limit        int    `form:"limit,default=10" binding:"min=1,max=100"`
	Sort         string `form:"sort,default=created_at" binding:"oneof=created_at security_deposit"`
	Order        string `form:"order,default=desc" binding:"oneof=asc desc"`
}

type ConsoleResponse struct {
	ID              int64                   `json:"id" example:"1"`
	Platform        ConsolePlatformResponse `json:"platform"`
	Availability    bool                    `json:"availability" example:"true"`
	SecurityDeposit int64                   `json:"security_deposit" example:"20000"`
}

type ConsoleRentalPlanResponse struct {
	ID           int64  `json:"id" example:"1"`
	Name         string `json:"name" example:"Sample Customer"`
	DurationDays int    `json:"duration_days" example:"7"`
	Price        int64  `json:"price" example:"10000"`
	IsActive     bool   `json:"is_active" example:"false"`
}

type ConsoleDetailResponse struct {
	ConsoleResponse
	RentalPlans []ConsoleRentalPlanResponse `json:"rental_plans"`
}
