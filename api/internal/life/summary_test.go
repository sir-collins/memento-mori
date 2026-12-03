package life

import (
	"errors"
	"testing"
	"time"
)

func TestBuildSummary(t *testing.T) {
	la := mustLoad(t, "America/Los_Angeles")
	birth := utcDate(1990, time.March, 14)
	leapBirth := utcDate(2000, time.February, 29)

	// Every case uses a target of 80 years: 80 * 52 = 4160 weeks.
	const target, total = 80, 4160

	cases := []struct {
		name  string
		birth time.Time
		now   time.Time
		want  Summary
	}{
		{"day of birth", birth, utcDate(1990, time.March, 14),
			Summary{target, total, 0, 1, 4159}},
		{"day 6 is still week 1", birth, utcDate(1990, time.March, 20),
			Summary{target, total, 0, 1, 4159}},
		{"day 7 starts week 2", birth, utcDate(1990, time.March, 21),
			Summary{target, total, 1, 2, 4158}},
		{"day 357 starts the last week", birth, utcDate(1991, time.March, 6),
			Summary{target, total, 51, 52, 4108}},
		{"day 364 folds into week 52", birth, utcDate(1991, time.March, 13),
			Summary{target, total, 51, 52, 4108}},
		{"first birthday is week 53 (row 2, week 1)", birth, utcDate(1991, time.March, 14),
			Summary{target, total, 52, 53, 4107}},
		{"29 Feb birth, day before 28 Feb", leapBirth, utcDate(2001, time.February, 27),
			Summary{target, total, 51, 52, 4108}},
		{"29 Feb birth, row 2 starts on 28 Feb", leapBirth, utcDate(2001, time.February, 28),
			Summary{target, total, 52, 53, 4107}},
		{
			// 23:30 on 27 Nov in LA is 28 Nov in UTC: day 258 vs 259 of the
			// row, which sit either side of a week boundary.
			"now uses the local calendar date", birth,
			time.Date(2026, time.November, 27, 23, 30, 0, 0, la),
			Summary{target, total, 1908, 1909, 2251},
		},
		{"birth in the future", utcDate(2030, time.January, 1), utcDate(2026, time.December, 4),
			Summary{target, total, 0, 0, 4160}},
		{"day before the target birthday", birth, utcDate(2070, time.March, 13),
			Summary{target, total, 4159, 4160, 0}},
		{"on the target birthday", birth, utcDate(2070, time.March, 14),
			Summary{target, total, 4160, 0, 0}},
		{"long past the target", birth, utcDate(2100, time.January, 1),
			Summary{target, total, 4160, 0, 0}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildSummary(tc.birth, tc.now, target)
			if err != nil {
				t.Fatalf("BuildSummary returned error: %v", err)
			}
			if got != tc.want {
				t.Errorf("BuildSummary(%v, %v, %d)\n got  %+v\n want %+v",
					tc.birth, tc.now, target, got, tc.want)
			}
			checkInvariant(t, got)
		})
	}
}

// checkInvariant asserts that lived, current and remaining weeks always add
// up to the whole grid. It catches off-by-one slips the fixed cases miss.
func checkInvariant(t *testing.T, s Summary) {
	t.Helper()
	current := 0
	if s.CurrentWeek > 0 {
		current = 1
	}
	if sum := s.WeeksLived + current + s.WeeksRemaining; sum != s.TotalWeeks {
		t.Errorf("invariant broken: lived %d + current %d + remaining %d = %d, want %d",
			s.WeeksLived, current, s.WeeksRemaining, sum, s.TotalWeeks)
	}
}

func TestBuildSummaryRejectsInvalidTarget(t *testing.T) {
	birth := utcDate(1990, time.March, 14)
	now := utcDate(2026, time.December, 4)

	for _, target := range []int{0, MaxTargetYears + 1} {
		got, err := BuildSummary(birth, now, target)
		if !errors.Is(err, ErrInvalidTargetYears) {
			t.Errorf("target %d: err = %v, want ErrInvalidTargetYears", target, err)
		}
		if got != (Summary{}) {
			t.Errorf("target %d: got %+v, want the zero Summary", target, got)
		}
	}
}
