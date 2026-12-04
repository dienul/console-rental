package dto

import "time"

type CreateTopupRequest struct {
	Amount            int64  `json:"amount" binding:"required,gte=10000,lte=1000000"`
	SenderName        string `json:"sender_name" binding:"required,max=100"`
	BankName          string `json:"bank_name" binding:"required,max=50"`
	TransferReference string `json:"transfer_reference" binding:"required,max=100"`
}

type TopupResponse struct {
	ID                int64      `json:"id"`
	Amount            int64      `json:"amount"`
	SenderName        string     `json:"sender_name"`
	BankName          string     `json:"bank_name"`
	TransferReference string     `json:"transfer_reference"`
	Status            string     `json:"status"`
	RejectionReason   *string    `json:"rejection_reason"`
	VerifiedBy        *int64     `json:"verified_by"`
	VerifiedAt        *time.Time `json:"verified_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type ListCustomerTopupRequest struct {
	Status string `form:"status" binding:"omitempty,max=20"`
	Page   int    `form:"page,default=1" binding:"min=1"`
	Limit  int    `form:"limit,default=10" binding:"min=1,max=100"`
	Order  string `form:"order,default=desc" binding:"oneof=asc desc"`
}

type ListAdminTopupRequest struct {
	Search string `form:"search" binding:"omitempty,max=255"`
	Status string `form:"status" binding:"omitempty,max=20"`
	Page   int    `form:"page,default=1" binding:"min=1"`
	Limit  int    `form:"limit,default=10" binding:"min=1,max=100"`
	Order  string `form:"order,default=desc" binding:"oneof=asc desc"`
}

type TopupCustomerResponse struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type AdminTopupResponse struct {
	TopupResponse
	Customer TopupCustomerResponse `json:"customer"`
}

type RejectTopupRequest struct {
	RejectionReason string `json:"rejection_reason" binding:"required,max=500"`
}
