package life

import (
	"testing"
	"time"

	// Builds the time-zone database into the test binary, so LoadLocation
	// works even on machines (or containers) without system tzdata.
	_ "time/tzdata"
)

// mustLoad returns a named time zone or stops the test.
func mustLoad(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("LoadLocation(%q): %v", name, err)
	}
	return loc
}

// utcDate builds a UTC-midnight date, the form every date in life uses.
func utcDate(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestDateOnlyKeepsLocalCalendarDate(t *testing.T) {
	nairobi := mustLoad(t, "Africa/Nairobi") // UTC+3
	la := mustLoad(t, "America/Los_Angeles") // UTC-8 in winter

	cases := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{"early morning east of UTC", time.Date(2026, time.December, 1, 1, 0, 0, 0, nairobi), utcDate(2026, time.December, 1)},
		{"late evening west of UTC", time.Date(2026, time.November, 30, 23, 30, 0, 0, la), utcDate(2026, time.November, 30)},
		{"already UTC midnight", utcDate(1990, time.March, 14), utcDate(1990, time.March, 14)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := dateOnly(tc.in)
			if !got.Equal(tc.want) || got.Location() != time.UTC {
				t.Fatalf("dateOnly(%v) = %v, want %v", tc.in, got, tc.want)
			}

			// The trap dateOnly avoids: converting to UTC first moves
			// these local times onto a different calendar day.
			if tc.in.Location() != time.UTC {
				if naive := tc.in.UTC().Truncate(day); naive.Equal(tc.want) {
					t.Errorf("expected the UTC-then-Truncate shortcut to get %v wrong, got %v", tc.in, naive)
				}
			}
		})
	}
}

func TestDaysBetween(t *testing.T) {
	ny := mustLoad(t, "America/New_York")

	cases := []struct {
		name string
		a, b time.Time
		want int
	}{
		{"same day", utcDate(2026, time.June, 1), utcDate(2026, time.June, 1), 0},
		{"one week", utcDate(2026, time.June, 1), utcDate(2026, time.June, 8), 7},
		{"across a new year", utcDate(2026, time.December, 30), utcDate(2027, time.January, 2), 3},
		{"across 29 February", utcDate(2028, time.February, 28), utcDate(2028, time.March, 1), 2},
		{"backwards is negative", utcDate(2026, time.June, 8), utcDate(2026, time.June, 1), -7},
		{
			// Clocks went forward on 8 March 2026 in New York: that day had 23 hours.
			"across a DST change",
			time.Date(2026, time.March, 7, 0, 0, 0, 0, ny),
			time.Date(2026, time.March, 9, 0, 0, 0, 0, ny),
			2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := daysBetween(tc.a, tc.b); got != tc.want {
				t.Fatalf("daysBetween(%v, %v) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// TestNaiveDayCountLosesADayAcrossDST records why daysBetween normalises first.
func TestNaiveDayCountLosesADayAcrossDST(t *testing.T) {
	ny := mustLoad(t, "America/New_York")
	a := time.Date(2026, time.March, 7, 0, 0, 0, 0, ny)
	b := time.Date(2026, time.March, 9, 0, 0, 0, 0, ny)

	if naive := int(b.Sub(a).Hours() / 24); naive != 1 {
		t.Fatalf("naive count = %d; expected the 23-hour day to make it 1", naive)
	}
}

func TestBirthdayInYear(t *testing.T) {
	ordinary := utcDate(1990, time.March, 14)
	leapDay := utcDate(2000, time.February, 29)

	cases := []struct {
		name  string
		birth time.Time
		year  int
		want  time.Time
	}{
		{"ordinary birthday", ordinary, 2026, utcDate(2026, time.March, 14)},
		{"29 Feb in a leap year", leapDay, 2028, utcDate(2028, time.February, 29)},
		{"29 Feb in a common year", leapDay, 2027, utcDate(2027, time.February, 28)},
		{"29 Feb in 2100 (century, not leap)", leapDay, 2100, utcDate(2100, time.February, 28)},
		{"29 Feb in 2400 (divisible by 400)", leapDay, 2400, utcDate(2400, time.February, 29)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := birthdayInYear(tc.birth, tc.year); !got.Equal(tc.want) {
				t.Fatalf("birthdayInYear(%v, %d) = %v, want %v", tc.birth, tc.year, got, tc.want)
			}
		})
	}
}
