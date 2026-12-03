package dto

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
