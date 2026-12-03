package domain

import (
	"context"
	"errors"
	"time"
)

const (
	RoleAdmin    = "admin"
	RoleCustomer = "customer"
)

type User struct {
	ID            int64     `gorm:"primaryKey;autoIncrement"`
	Name          string    `gorm:"type:varchar(100);not null"`
	Email         string    `gorm:"type:varchar(255);not null;unique"`
	Password      string    `gorm:"type:varchar(255);not null" json:"-"`
	Role          string    `gorm:"type:varchar(20);not null;default:customer;check:chk_users_role,role IN ('admin','customer')"`
	DepositAmount int64     `gorm:"not null;default:0;check:chk_users_balance,deposit_amount >= 0"`
	CreatedAt     time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt     time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidUserInput   = errors.New("invalid user input")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type UserRepository interface {
	Create(ctx context.Context, user *User) error

	FindByEmail(
		ctx context.Context,
		email string,
	) (*User, error)

	FindByID(
		ctx context.Context,
		id int64,
	) (*User, error)
}
