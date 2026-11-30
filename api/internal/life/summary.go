package life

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
