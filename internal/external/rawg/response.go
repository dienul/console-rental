package rawg

type Platform struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	YearStart *int   `json:"year_start"`
}

type ParentPlatform struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	Slug      string     `json:"slug"`
	Platforms []Platform `json:"platforms"`
}

type ParentPlatformsResponse struct {
	Next    string           `json:"next"`
	Count   int              `json:"count"`
	Results []ParentPlatform `json:"results"`
}
