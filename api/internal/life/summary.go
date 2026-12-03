package life

import "time"

// WeeksPerYear is how many grid cells one year of life gets. Each row of the
// grid starts on a birthday, and the one or two leftover days of a year fold
// into week 52 (the "week-53 rule" in the roadmap).
const WeeksPerYear = 52

// MaxTargetYears is the largest target age the tracker accepts. It sits a
// little above the oldest recorded human lifespan.
const MaxTargetYears = 120

// Summary holds the headline numbers for one life, measured at a moment in
// time. Its zero value means "nothing computed yet": every count is 0.
type Summary struct {
	// TargetYears is the age the grid runs to, between 1 and MaxTargetYears.
	TargetYears int
	// TotalWeeks is TargetYears * WeeksPerYear: the number of cells in the grid.
	TotalWeeks int
	// WeeksLived counts the weeks fully lived before the current one.
	WeeksLived int
	// CurrentWeek is the 1-based index of the week in progress, or 0 when it
	// falls outside the grid (birth in the future, or past TargetYears).
	CurrentWeek int
	// WeeksRemaining counts the weeks after the current one, never below 0.
	WeeksRemaining int
}

// ValidateTargetYears reports whether years is an acceptable target age. It
// returns ErrInvalidTargetYears when years is outside 1..MaxTargetYears, and
// nil otherwise.
func ValidateTargetYears(years int) error {
	if years < 1 || years > MaxTargetYears {
		return ErrInvalidTargetYears
	}
	return nil
}

// BuildSummary returns the week counts for someone born on birthDate who
// aims to reach targetYears, measured on the calendar date of now.
//
// Both times are reduced to their calendar dates in their own locations, so
// pass now in the user's time zone. BuildSummary never reads the clock
// itself, which keeps it deterministic.
//
// Out-of-range lives are clamped, not rejected: a birthDate after now gives
// every week remaining, and an age of targetYears or more gives every week
// lived. In both cases CurrentWeek is 0. For any successful result,
//
//	WeeksLived + (1 if CurrentWeek > 0) + WeeksRemaining == TotalWeeks
//
// It returns ErrInvalidTargetYears, and a zero Summary, when targetYears is
// outside 1..MaxTargetYears.
func BuildSummary(birthDate, now time.Time, targetYears int) (Summary, error) {
	if err := ValidateTargetYears(targetYears); err != nil {
		return Summary{}, err
	}

	birth, today := dateOnly(birthDate), dateOnly(now)
	s := Summary{
		TargetYears: targetYears,
		TotalWeeks:  targetYears * WeeksPerYear,
	}

	if today.Before(birth) {
		s.WeeksRemaining = s.TotalWeeks
		return s, nil
	}

	age, week := weekPosition(birth, today)
	if age >= targetYears {
		s.WeeksLived = s.TotalWeeks
		return s, nil
	}

	pos := age*WeeksPerYear + week // 0-based index into the whole grid
	s.WeeksLived = pos
	s.CurrentWeek = pos + 1
	s.WeeksRemaining = s.TotalWeeks - s.CurrentWeek
	return s, nil
}

// weekPosition locates today in the grid of someone born on birth. Both must
// be UTC-midnight dates (see dateOnly), with today on or after birth.
//
// age is the number of completed years: the grid row. week is the 0-based
// week within that row. Rows start on each birthday and hold WeeksPerYear
// weeks of 7 days, except the last, which also takes the 1–2 leftover days
// of the year. That cap is the week-53 rule: there is never a week 53.
func weekPosition(birth, today time.Time) (age, week int) {
	age = today.Year() - birth.Year()
	if today.Before(birthdayInYear(birth, today.Year())) {
		age--
	}

	lastBirthday := birthdayInYear(birth, birth.Year()+age)
	week = min(daysBetween(lastBirthday, today)/7, WeeksPerYear-1)
	return age, week
}
