package domain

import "time"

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
