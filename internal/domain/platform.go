package domain

import (
	"context"
	"errors"
	"time"
)

const (
	CategoryPlayStation = "PlayStation"
	CategoryXbox        = "Xbox"
	CategoryNintendo    = "Nintendo"
)

var (
	ErrRAWGAPI                 = errors.New("RAWG API error")
	ErrInvalidCategory         = errors.New("invalid platform category")
	ErrInvalidPagination       = errors.New("invalid pagination")
	ErrPlatformAlreadyImported = errors.New("platform already imported")
	ErrRAWGPlatformNotFound    = errors.New("RAWG platform not found")
	ErrUnsupportedPlatform     = errors.New("unsupported platform category")
	ErrPlatformNotFound        = errors.New("platform not found")
	ErrInvalidPlatformID       = errors.New("invalid platform id")
	ErrInvalidSort             = errors.New("invalid sort")
	ErrInvalidOrder            = errors.New("invalid order")
)

type Platform struct {
	ID             int64     `gorm:"primaryKey;autoIncrement"`
	RawgPlatformID int       `gorm:"type:integer;not null;unique"`
	Name           string    `gorm:"type:varchar(150);not null"`
	Slug           string    `gorm:"type:varchar(150);not null"`
	Category       string    `gorm:"type:varchar(50);not null;check:chk_platform_category,category IN ('PlayStation','Xbox','Nintendo')"`
	YearStart      *int      `gorm:"type:integer"`
	CreatedAt      time.Time `gorm:"type:timestamptz;not null;default:now()"`
	UpdatedAt      time.Time `gorm:"type:timestamptz;not null;default:now()"`
}

type PlatformWithStock struct {
	Platform
	TotalUnits     int64
	AvailableUnits int64
}

type PlatformFilter struct {
	Search   string
	Category string
	Sort     string
	Order    string
	Limit    int
	Offset   int
}

type PlatformRepository interface {
	GetImportedRAWGIDs(
		ctx context.Context,
	) ([]int, error)

	FindByRAWGID(
		ctx context.Context,
		rawgID int,
	) (*Platform, error)

	Create(
		ctx context.Context,
		platform *Platform,
	) error

	FindAll(
		ctx context.Context,
		filter PlatformFilter,
	) ([]PlatformWithStock, int64, error)

	FindByID(
		ctx context.Context,
		id int64,
	) (*PlatformWithStock, error)
}
