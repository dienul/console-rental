package pagination

import "math"

type Params struct {
	Page  int
	Limit int
}

type Result struct {
	Page       int
	Limit      int
	TotalItems int64
	TotalPages int
}

func (p Params) IsValid() bool {
	return p.Page >= 1 &&
		p.Limit >= 1 &&
		p.Limit <= 100 &&
		p.Page-1 <= math.MaxInt/p.Limit
}

func (p Params) Offset() int {
	return (p.Page - 1) * p.Limit
}

func NewResult(
	params Params,
	totalItems int64,
) Result {

	totalPages := 0

	if totalItems > 0 {
		totalPages = int(
			(totalItems-1)/int64(params.Limit) + 1,
		)
	}

	return Result{
		Page:       params.Page,
		Limit:      params.Limit,
		TotalItems: totalItems,
		TotalPages: totalPages,
	}
}
