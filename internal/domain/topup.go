package domain

import (
	"context"
	"errors"
	"time"
)

const (
	TopupStatusPending  = "pending"
	TopupStatusApproved = "approved"
	TopupStatusRejected = "rejected"
)

type Topup struct {
	ID                int64   `gorm:"primaryKey;autoIncrement"`
	UserID            int64   `gorm:"not null;index:idx_topup_user_status"`
	Amount            int64   `gorm:"not null;check:chk_topup_amount,amount BETWEEN 10000 AND 1000000"`
	SenderName        string  `gorm:"type:varchar(100);not null"`
	BankName          string  `gorm:"type:varchar(50);not null;index:idx_topup_transfer;uniqueIndex:idx_approved_transfer,where:status = 'approved'"`
	TransferReference string  `gorm:"type:varchar(100);not null;index:idx_topup_transfer;uniqueIndex:idx_approved_transfer,where:status = 'approved'"`
	Status            string  `gorm:"type:varchar(20);not null;default:pending;index:idx_topup_user_status;check:chk_topup_status,status IN ('pending','approved','rejected')"`
	RejectionReason   *string `gorm:"type:text"`
	VerifiedBy        *int64
	VerifiedAt        *time.Time `gorm:"type:timestamptz"`
	CreatedAt         time.Time  `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt         time.Time  `gorm:"type:timestamptz;not null;default:now()"`

	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT;"`

	VerifiedAdmin *User `gorm:"foreignKey:VerifiedBy;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT;"`
}

var (
	ErrTopupNotFound           = errors.New("topup not found")
	ErrInvalidTopupInput       = errors.New("invalid topup input")
	ErrTopupAlreadyProcessed   = errors.New("topup already processed")
	ErrTransferAlreadyCredited = errors.New("transfer already credited")
	ErrInvalidTopupStatus      = errors.New("invalid topup status")
)

const (
	MinTopupAmount int64 = 10000
	MaxTopupAmount int64 = 1000000
)

type AdminTopupFilter struct {
	Search string
	Status string
	Order  string
	Limit  int
	Offset int
}

type CustomerTopupFilter struct {
	UserID int64
	Status string
	Order  string
	Limit  int
	Offset int
}

type TopupRepository interface {
	Create(
		ctx context.Context,
		topup *Topup,
	) error

	FindAllByUserID(
		ctx context.Context,
		filter CustomerTopupFilter,
	) ([]Topup, int64, error)

	FindByIDAndUserID(
		ctx context.Context,
		id int64,
		userID int64,
	) (*Topup, error)

	FindAll(
		ctx context.Context,
		filter AdminTopupFilter,
	) ([]Topup, int64, error)

	FindByID(
		ctx context.Context,
		id int64,
	) (*Topup, error)

	Approve(
		ctx context.Context,
		topupID int64,
		adminID int64,
	) (*Topup, error)

	Reject(
		ctx context.Context,
		topupID int64,
		adminID int64,
		reason string,
	) (*Topup, error)
}
