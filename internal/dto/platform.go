package dto

import "time"

type ExplorePlatformRequest struct {
	Search   string `form:"search" binding:"omitempty,max=150"`
	Category string `form:"category" binding:"omitempty,max=50"`
	Page     int    `form:"page,default=1" binding:"min=1"`
	Limit    int    `form:"limit,default=10" binding:"min=1,max=100"`
}

type ExplorePlatformResponse struct {
	RawgPlatformID int    `json:"rawg_platform_id" example:"15"`
	Name           string `json:"name" example:"Sample Customer"`
	Slug           string `json:"slug"`
	Category       string `json:"category" example:"Xbox"`
	YearStart      *int   `json:"year_start"`
	IsImported     bool   `json:"is_imported"`
}

type ImportPlatformRequest struct {
	RawgPlatformID int `json:"rawg_platform_id" binding:"required,gt=0" example:"15"`
}

type PlatformResponse struct {
	ID             int64     `json:"id" example:"1"`
	RawgPlatformID int       `json:"rawg_platform_id" example:"15"`
	Name           string    `json:"name" example:"Sample Customer"`
	Slug           string    `json:"slug"`
	Category       string    `json:"category" example:"Xbox"`
	YearStart      *int      `json:"year_start"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ListPlatformRequest struct {
	Search   string `form:"search" binding:"omitempty,max=150"`
	Category string `form:"category" binding:"omitempty,max=50"`
	Page     int    `form:"page,default=1" binding:"min=1"`
	Limit    int    `form:"limit,default=10" binding:"min=1,max=100"`
	Sort     string `form:"sort,default=created_at" binding:"oneof=created_at name"`
	Order    string `form:"order,default=desc" binding:"oneof=asc desc"`
}

type PlatformListResponse struct {
	ID             int64  `json:"id" example:"1"`
	Name           string `json:"name" example:"Sample Customer"`
	Category       string `json:"category" example:"Xbox"`
	YearStart      *int   `json:"year_start"`
	TotalUnits     int64  `json:"total_units"`
	AvailableUnits int64  `json:"available_units"`
}

type PlatformDetailResponse struct {
	PlatformResponse
	TotalUnits     int64 `json:"total_units"`
	AvailableUnits int64 `json:"available_units"`
}
