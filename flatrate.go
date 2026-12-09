// Package flatrate provides flat-rate vs hourly pricing math for freelance
// and contract engagements: implied hourly rate of a flat quote, break-even
// hours against an hourly rate, and retainer annualization.
//
// All functions validate inputs and return errors rather than negative or
// nonsensical results.
package flatrate

import (
	"errors"
	"fmt"
	"math"
)

// ErrNegative is returned when a money or hour input is negative.
var ErrNegative = errors.New("flatrate: inputs must be non-negative")

// ErrZero is returned when a divisor would be zero.
var ErrZero = errors.New("flatrate: divisor must be greater than zero")

// EffectiveHourly returns the implied hourly rate of a flat-rate quote:
// flatFee divided by estimatedHours.
func EffectiveHourly(flatFee, estimatedHours float64) (float64, error) {
	if flatFee < 0 || estimatedHours < 0 {
		return 0, fmt.Errorf("%w: flatFee=%v hours=%v", ErrNegative, flatFee, estimatedHours)
	}
	if estimatedHours == 0 {
		return 0, fmt.Errorf("%w: estimatedHours", ErrZero)
	}
	return flatFee / estimatedHours, nil
}

// BreakEvenHours returns the number of billed hours at which hourly billing
// at hourlyRate costs the same as a flat fee. Below the break-even the flat
// quote costs more per hour; above it the flat quote wins.
func BreakEvenHours(flatFee, hourlyRate float64) (float64, error) {
	if flatFee < 0 || hourlyRate < 0 {
		return 0, fmt.Errorf("%w: flatFee=%v hourlyRate=%v", ErrNegative, flatFee, hourlyRate)
	}
	if hourlyRate == 0 {
		return 0, fmt.Errorf("%w: hourlyRate", ErrZero)
	}
	return flatFee / hourlyRate, nil
}

// AnnualCost returns the yearly cost of a monthly retainer over months
// billing cycles, with a precision floor at whole cents to avoid float drift
// in long summaries.
func AnnualCost(monthly float64, months int) (float64, error) {
	if monthly < 0 {
		return 0, fmt.Errorf("%w: monthly=%v", ErrNegative, monthly)
	}
	if months <= 0 {
		return 0, fmt.Errorf("%w: months must be positive, got %d", ErrZero, months)
	}
	total := monthly * float64(months)
	if math.Abs(total) < 0.005 {
		total = 0
	}
	return math.Round(total*100) / 100, nil
}
