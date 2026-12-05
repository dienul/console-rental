package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRentalComputedStatus(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name,
		status,
		want string
		offset time.Duration
	}{
		{"before_due", RentalStatusRented, RentalStatusRented, time.Second},
		{"at_due", RentalStatusRented, RentalStatusRented, 0},
		{"past_due", RentalStatusRented, RentalStatusOverdue, -time.Second},
		{"returned_after_due", RentalStatusReturned, RentalStatusReturned, -time.Second},
	} {
		t.Run(
			tt.name,
			func(t *testing.T) {
				rental := Rental{Status: tt.status, DueDate: now.Add(tt.offset)}
				assert.Equal(t, tt.want, rental.ComputedStatus(now))
				assert.Equal(t, tt.status, rental.Status)
			},
		)
	}
}
