package pagination

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPagination(t *testing.T) {
	for _, tt := range []struct {
		name   string
		params Params
		valid  bool
	}{
		{
			"minimum",
			Params{
				1,
				1,
			},
			true,
		},
		{
			"maximum_limit",
			Params{
				1,
				100,
			},
			true,
		},
		{
			"zero_page",
			Params{
				0,
				10,
			},
			false,
		},
		{
			"zero_limit",
			Params{
				1,
				0,
			},
			false,
		},
		{
			"over_limit",
			Params{
				1,
				101,
			},
			false,
		},
		{
			"overflow",
			Params{
				math.MaxInt,
				100,
			},
			false,
		},
	} {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.valid, tt.params.IsValid()) })
	}

	p := Params{3, 10}
	assert.Equal(t, 20, p.Offset())
	assert.Equal(t, Result{3, 10, 21, 3}, NewResult(p, 21))
	assert.Equal(t, Result{3, 10, 0, 0}, NewResult(p, 0))
}
