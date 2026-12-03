package domain

import (
	"context"
	"errors"
	"time"
)

type Console struct {
	ID              int64     `gorm:"primaryKey;autoIncrement"`
	PlatformID      int64     `gorm:"not null;index"`
	SerialNumber    string    `gorm:"type:varchar(100);not null;unique"`
	Availability    bool      `gorm:"not null;default:true;index"`
	SecurityDeposit int64     `gorm:"not null;check:chk_console_deposit,security_deposit > 0"`
	CreatedAt       time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt       time.Time `gorm:"type:timestamptz;not null;default:now()"`

	Platform Platform `gorm:"foreignKey:PlatformID;references:ID;constraint:OnUpdate:RESTRICT,OnDelete:RESTRICT;"`
}

type ConsoleFilter struct {
	Search       string
	PlatformID   int64
	Category     string
	Availability *bool
	Sort         string
	Order        string
	Limit        int
	Offset       int
}

type ConsoleWithPlans struct {
	Console
	RentalPlans []RentalPlan
}

var (
	ErrConsoleNotFound           = errors.New("console not found")
	ErrSerialNumberAlreadyExists = errors.New("serial number already exists")
	ErrInvalidConsoleInput       = errors.New("invalid console input")
	ErrConsoleCurrentlyRented    = errors.New("console is currently rented")
)

type ConsoleRepository interface {
	Create(
		ctx context.Context,
		console *Console,
	) error

	FindBySerialNumber(
		ctx context.Context,
		serialNumber string,
	) (*Console, error)

	Update(
		ctx context.Context,
		id int64,
		serialNumber string,
		securityDeposit int64,
	) (*Console, error)

	FindAll(
		ctx context.Context,
		filter ConsoleFilter,
	) ([]Console, int64, error)

	FindByID(
		ctx context.Context,
		id int64,
	) (*ConsoleWithPlans, error)
}
