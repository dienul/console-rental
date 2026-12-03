package dto

import "time"

type ExplorePlatformRequest struct {
	Search   string `form:"search" binding:"omitempty,max=150"`
	Category string `form:"category" binding:"omitempty,max=50"`
	Page     int    `form:"page,default=1" binding:"min=1"`
	Limit    int    `form:"limit,default=10" binding:"min=1,max=100"`
}

type ExplorePlatformResponse struct {
	RawgPlatformID int    `json:"rawg_platform_id"`
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	Category       string `json:"category"`
	YearStart      *int   `json:"year_start"`
	IsImported     bool   `json:"is_imported"`
}

type ImportPlatformRequest struct {
	RawgPlatformID int `json:"rawg_platform_id" binding:"required,gt=0"`
}

type PlatformResponse struct {
	ID             int64     `json:"id"`
	RawgPlatformID int       `json:"rawg_platform_id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	Category       string    `json:"category"`
	YearStart      *int      `json:"year_start"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
