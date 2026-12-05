package dto

import "time"

type CreateRentalRequest struct {
	ConsoleID    int64 `json:"console_id" binding:"required,gt=0" example:"1"`
	RentalPlanID int64 `json:"rental_plan_id" binding:"required,gt=0" example:"1"`
}

type RentalConsoleResponse struct {
	ID       int64                   `json:"id" example:"1"`
	Platform ConsolePlatformResponse `json:"platform"`
}

type RentalPlanSnapshotResponse struct {
	ID           int64  `json:"id" example:"1"`
	Name         string `json:"name" example:"Sample Customer"`
	DurationDays int    `json:"duration_days" example:"7"`
}

type CreateRentalResponse struct {
	ID               int64                      `json:"id" example:"1"`
	Console          RentalConsoleResponse      `json:"console"`
	RentalPlan       RentalPlanSnapshotResponse `json:"rental_plan"`
	RentalCost       int64                      `json:"rental_cost" example:"10000"`
	SecurityDeposit  int64                      `json:"security_deposit" example:"20000"`
	TotalPayment     int64                      `json:"total_payment" example:"30000"`
	RemainingBalance int64                      `json:"remaining_balance" example:"20000"`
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
	ID              int64                      `json:"id" example:"1"`
	Console         RentalConsoleResponse      `json:"console"`
	RentalPlan      RentalPlanSnapshotResponse `json:"rental_plan"`
	RentalCost      int64                      `json:"rental_cost" example:"10000"`
	SecurityDeposit int64                      `json:"security_deposit" example:"20000"`
	TotalPayment    int64                      `json:"total_payment" example:"30000"`
	Status          string                     `json:"status"`
	IsOverdue       bool                       `json:"is_overdue"`
	RentedAt        time.Time                  `json:"rented_at"`
	DueDate         time.Time                  `json:"due_date"`
	ReturnedAt      *time.Time                 `json:"returned_at"`
	CreatedAt       time.Time                  `json:"created_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
}

type ListAdminRentalRequest struct {
	Search     string `form:"search" binding:"omitempty,max=255"`
	Status     string `form:"status" binding:"omitempty,max=20"`
	PlatformID int64  `form:"platform_id" binding:"omitempty,gt=0"`
	Page       int    `form:"page,default=1" binding:"min=1"`
	Limit      int    `form:"limit,default=10" binding:"min=1,max=100"`
	Order      string `form:"order,default=desc" binding:"oneof=asc desc"`
}

type RentalCustomerResponse struct {
	ID    int64  `json:"id" example:"1"`
	Name  string `json:"name" example:"Sample Customer"`
	Email string `json:"email" example:"customer@example.test"`
}

type AdminRentalConsoleResponse struct {
	RentalConsoleResponse
	SerialNumber string `json:"serial_number" example:"DEMO-001"`
}

type AdminRentalResponse struct {
	RentalResponse
	Console    AdminRentalConsoleResponse `json:"console"`
	Customer   RentalCustomerResponse     `json:"customer"`
	ReturnedBy *int64                     `json:"returned_by"`
}

type ReturnRentalResponse struct {
	ID             int64      `json:"id" example:"1"`
	ConsoleID      int64      `json:"console_id" example:"1"`
	UserID         int64      `json:"user_id"`
	Status         string     `json:"status"`
	RefundedAmount int64      `json:"refunded_amount" example:"20000"`
	ReturnedBy     *int64     `json:"returned_by"`
	ReturnedAt     *time.Time `json:"returned_at"`
	Availability   bool       `json:"availability" example:"true"`
}
