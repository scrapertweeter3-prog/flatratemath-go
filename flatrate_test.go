package flatrate

import (
	"errors"
	"testing"
)

func TestEffectiveHourly(t *testing.T) {
	rate, err := EffectiveHourly(4800, 60)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rate != 80 {
		t.Fatalf("want 80, got %v", rate)
	}
	if _, err := EffectiveHourly(100, 0); !errors.Is(err, ErrZero) {
		t.Fatalf("want ErrZero, got %v", err)
	}
	if _, err := EffectiveHourly(-1, 10); !errors.Is(err, ErrNegative) {
		t.Fatalf("want ErrNegative, got %v", err)
	}
}

func TestBreakEvenHours(t *testing.T) {
	be, err := BreakEvenHours(2400, 60)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if be != 40 {
		t.Fatalf("want 40, got %v", be)
	}
	if _, err := BreakEvenHours(500, 0); !errors.Is(err, ErrZero) {
		t.Fatalf("want ErrZero, got %v", err)
	}
}

func TestAnnualCost(t *testing.T) {
	total, err := AnnualCost(199.99, 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 2399.88 {
		t.Fatalf("want 2399.88, got %v", total)
	}
	if _, err := AnnualCost(50, 0); err == nil {
		t.Fatal("want error for zero months, got nil")
	}
	if _, err := AnnualCost(-5, 12); !errors.Is(err, ErrNegative) {
		t.Fatalf("want ErrNegative, got %v", err)
	}
}
