package domain

import "time"

const (
	RentalStatusRented   = "rented"
	RentalStatusReturned = "returned"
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
