package life

import (
	"errors"
	"fmt"
	"testing"
)

func TestValidateTargetYears(t *testing.T) {
	cases := []struct {
		name    string
		years   int
		wantErr bool
	}{
		{"negative", -5, true},
		{"zero", 0, true},
		{"lower bound", 1, false},
		{"typical", 80, false},
		{"upper bound", MaxTargetYears, false},
		{"just over the cap", MaxTargetYears + 1, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateTargetYears(tc.years)
			if got := errors.Is(err, ErrInvalidTargetYears); got != tc.wantErr {
				t.Fatalf("ValidateTargetYears(%d) = %v, want error: %t", tc.years, err, tc.wantErr)
			}
		})
	}
}

func TestErrInvalidTargetYearsSurvivesWrapping(t *testing.T) {
	wrapped := fmt.Errorf("parse request: %w", ValidateTargetYears(0))
	if !errors.Is(wrapped, ErrInvalidTargetYears) {
		t.Fatalf("errors.Is lost the sentinel through %%w wrapping: %v", wrapped)
	}
}

func TestWeekStatusValid(t *testing.T) {
	cases := []struct {
		status WeekStatus
		want   bool
	}{
		{WeekPast, true},
		{WeekCurrent, true},
		{WeekFuture, true},
		{WeekStatus("banana"), false},
		{WeekStatus(""), false},
	}

	for _, tc := range cases {
		if got := tc.status.Valid(); got != tc.want {
			t.Errorf("WeekStatus(%q).Valid() = %t, want %t", tc.status, got, tc.want)
		}
	}
}
