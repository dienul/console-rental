package domain

import (
	"context"
	"errors"
	"time"
)

const (
	PlanWeekly  = "Weekly"
	PlanMonthly = "Monthly"
	PlanYearly  = "Yearly"
)

type RentalPlan struct {
	ID           int64     `gorm:"primaryKey;autoIncrement"`
	PlatformID   int64     `gorm:"not null;uniqueIndex:idx_platform_duration"`
	Name         string    `gorm:"type:varchar(50);not null"`
	DurationDays int       `gorm:"type:integer;not null;uniqueIndex:idx_platform_duration;check:chk_plan_duration,duration_days IN (7,30,365)"`
	Price        int64     `gorm:"not null;check:chk_plan_price,price > 0"`
	IsActive     bool      `gorm:"not null;default:true"`
	CreatedAt    time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;not null;default:now()"`

	Platform Platform `gorm:"foreignKey:PlatformID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT;"`
}

var (
	ErrRentalPlanNotFound      = errors.New("rental plan not found")
	ErrRentalPlanAlreadyExists = errors.New("rental plan already exists")
	ErrInvalidRentalPlanInput  = errors.New("invalid rental plan input")
)

type RentalPlanRepository interface {
	Create(
		ctx context.Context,
		plan *RentalPlan,
	) error

	FindByPlatformAndDuration(
		ctx context.Context,
		platformID int64,
		durationDays int,
	) (*RentalPlan, error)

	UpdatePrice(
		ctx context.Context,
		id int64,
		price int64,
	) (*RentalPlan, error)

	UpdateStatus(
		ctx context.Context,
		id int64,
		isActive bool,
	) (*RentalPlan, error)

	FindActiveByPlatformID(
		ctx context.Context,
		platformID int64,
	) ([]RentalPlan, error)
}
