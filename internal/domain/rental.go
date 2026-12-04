package domain

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	RentalStatusRented   = "rented"
	RentalStatusReturned = "returned"
	RentalStatusOverdue  = "overdue"
)

var (
	ErrRentalNotFound        = errors.New("rental not found")
	ErrInvalidRentalInput    = errors.New("invalid rental input")
	ErrConsoleNotAvailable   = errors.New("console not available")
	ErrRentalPlanInactive    = errors.New("rental plan is inactive")
	ErrRentalPlanMismatch    = errors.New("rental plan does not match console platform")
	ErrInsufficientBalance   = errors.New("insufficient balance")
	ErrOverdueRentalExists   = errors.New("overdue rental exists")
	ErrRentalAlreadyReturned = errors.New("rental already returned")
	ErrInvalidRentalStatus   = errors.New("invalid rental status")
)

type Rental struct {
	ID              int64      `gorm:"primaryKey;autoIncrement"`
	UserID          int64      `gorm:"not null;index:idx_rental_user_status"`
	ConsoleID       int64      `gorm:"not null;index:idx_rental_console_status;uniqueIndex:idx_active_console,where:status = 'rented'"`
	RentalPlanID    int64      `gorm:"not null;index"`
	DurationDays    int        `gorm:"type:integer;not null;check:chk_rental_duration,duration_days IN (7,30,365)"`
	RentalCost      int64      `gorm:"not null;check:chk_rental_cost,rental_cost > 0"`
	SecurityDeposit int64      `gorm:"not null;check:chk_rental_deposit,security_deposit > 0"`
	Status          string     `gorm:"type:varchar(20);not null;default:rented;index:idx_rental_user_status;index:idx_rental_console_status;check:chk_rental_status,status IN ('rented','returned')"`
	RentedAt        time.Time  `gorm:"type:timestamptz;not null"`
	DueDate         time.Time  `gorm:"type:timestamptz;not null;index;check:chk_rental_due_date,due_date > rented_at"`
	ReturnedAt      *time.Time `gorm:"type:timestamptz"`
	ReturnedBy      *int64
	CreatedAt       time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt       time.Time `gorm:"type:timestamptz;not null;default:now()"`

	User        User       `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT;"`
	Console     Console    `gorm:"foreignKey:ConsoleID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT;"`
	RentalPlan  RentalPlan `gorm:"foreignKey:RentalPlanID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT;"`
	ReturnAdmin *User      `gorm:"foreignKey:ReturnedBy;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT;"`
}

func (r Rental) IsOverdue(now time.Time) bool {
	return r.Status == RentalStatusRented &&
		now.After(r.DueDate)
}

func (r Rental) ComputedStatus(now time.Time) string {

	if r.IsOverdue(now) {
		return RentalStatusOverdue
	}

	return r.Status
}

type InsufficientBalanceError struct {
	AvailableBalance int64
	RequiredBalance  int64
}

func (e *InsufficientBalanceError) Error() string {
	return fmt.Sprintf(
		"insufficient balance: available %d, required %d",
		e.AvailableBalance,
		e.RequiredBalance,
	)
}

func (e *InsufficientBalanceError) Unwrap() error {
	return ErrInsufficientBalance
}

type CreateRentalResult struct {
	Rental           Rental
	RemainingBalance int64
}

type CustomerRentalFilter struct {
	UserID     int64
	PlatformID int64
	Status     string
	Order      string
	Limit      int
	Offset     int
	Now        time.Time
}

type AdminRentalFilter struct {
	Search     string
	PlatformID int64
	Status     string
	Order      string
	Limit      int
	Offset     int
	Now        time.Time
}

type ReturnRentalResult struct {
	Rental         Rental
	RefundedAmount int64
	Availability   bool
}

type RentalRepository interface {
	Create(
		ctx context.Context,
		userID int64,
		consoleID int64,
		rentalPlanID int64,
	) (*CreateRentalResult, error)

	FindAllByUserID(
		ctx context.Context,
		filter CustomerRentalFilter,
	) ([]Rental, int64, error)

	FindByIDAndUserID(
		ctx context.Context,
		rentalID int64,
		userID int64,
	) (*Rental, error)

	FindAll(
		ctx context.Context,
		filter AdminRentalFilter,
	) ([]Rental, int64, error)

	FindByID(
		ctx context.Context,
		rentalID int64,
	) (*Rental, error)

	Return(
		ctx context.Context,
		rentalID int64,
		adminID int64,
	) (*ReturnRentalResult, error)
}
