package dto

import "time"

type CreateRentalRequest struct {
	ConsoleID    int64 `json:"console_id" binding:"required,gt=0"`
	RentalPlanID int64 `json:"rental_plan_id" binding:"required,gt=0"`
}

type RentalConsoleResponse struct {
	ID       int64                   `json:"id"`
	Platform ConsolePlatformResponse `json:"platform"`
}

type RentalPlanSnapshotResponse struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	DurationDays int    `json:"duration_days"`
}

type CreateRentalResponse struct {
	ID               int64                      `json:"id"`
	Console          RentalConsoleResponse      `json:"console"`
	RentalPlan       RentalPlanSnapshotResponse `json:"rental_plan"`
	RentalCost       int64                      `json:"rental_cost"`
	SecurityDeposit  int64                      `json:"security_deposit"`
	TotalPayment     int64                      `json:"total_payment"`
	RemainingBalance int64                      `json:"remaining_balance"`
	Status           string                     `json:"status"`
	RentedAt         time.Time                  `json:"rented_at"`
	DueDate          time.Time                  `json:"due_date"`
}

type ListCustomerRentalRequest struct {
	Status     string `form:"status" binding:"omitempty,max=20"`
	PlatformID int64  `form:"platform_id" binding:"omitempty,gt=0"`
	Page       int    `form:"page,default=1" binding:"min=1"`
	Limit      int    `form:"limit,default=10" binding:"min=1,max=100"`
	Order      string `form:"order,default=desc" binding:"oneof=asc desc"`
}

type RentalResponse struct {
	ID              int64                      `json:"id"`
	Console         RentalConsoleResponse      `json:"console"`
	RentalPlan      RentalPlanSnapshotResponse `json:"rental_plan"`
	RentalCost      int64                      `json:"rental_cost"`
	SecurityDeposit int64                      `json:"security_deposit"`
	TotalPayment    int64                      `json:"total_payment"`
	Status          string                     `json:"status"`
	IsOverdue       bool                       `json:"is_overdue"`
	RentedAt        time.Time                  `json:"rented_at"`
	DueDate         time.Time                  `json:"due_date"`
	ReturnedAt      *time.Time                 `json:"returned_at"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
}
