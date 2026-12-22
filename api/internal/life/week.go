package life

import "time"

// WeekStatus says where one week of the grid sits relative to now. It is a
// named string type, which is Go's usual stand-in for an enum.
type WeekStatus string

// The three states a week can be in. String values (rather than iota ints)
// read well in logs and come out of the JSON API unchanged.
const (
	WeekPast    WeekStatus = "past"
	WeekCurrent WeekStatus = "current"
	WeekFuture  WeekStatus = "future"
)

// Valid reports whether s is one of the defined statuses. The type alone
// can't guarantee that: WeekStatus("banana") still compiles.
func (s WeekStatus) Valid() bool {
	switch s {
	case WeekPast, WeekCurrent, WeekFuture:
		return true
	default:
		return false
	}
}

// Week is one cell of the life grid.
//
// Start and End are calendar dates as UTC midnight, and End is inclusive: a
// cell covering 14–20 March has Start 14 March and End 20 March. The next
// cell starts the day after End.
type Week struct {
	// Index is the 1-based position in the whole grid, 1..TotalWeeks.
	Index int
	// Year is the grid row: completed years of age, from 0.
	Year int
	// WeekOfYear is the 1-based week within the row, 1..WeeksPerYear.
	WeekOfYear int
	// Start is the first day of the week.
	Start time.Time
	// End is the last day of the week, inclusive.
	End time.Time
	// Status places the week relative to now.
	Status WeekStatus
}

// BuildWeeks returns every cell of the grid for someone born on birthDate
// who aims to reach targetYears, with statuses measured on the calendar date
// of now. It returns targetYears * WeeksPerYear cells in order.
//
// Each row starts on a birthday (see birthdayInYear). Weeks 1–51 of a row
// last 7 days. Week 52 runs to the day before the next birthday, so it lasts
// 8 days, or 9 when the row is 366 days long. That is the week-53 rule.
//
// Statuses come from BuildSummary, so the grid always agrees with the
// counter, including its clamping. It returns ErrInvalidTargetYears, and a
// nil slice, when targetYears is outside 1..MaxTargetYears.
func BuildWeeks(birthDate, now time.Time, targetYears int) ([]Week, error) {
	s, err := BuildSummary(birthDate, now, targetYears)
	if err != nil {
		return nil, err
	}

	birth := dateOnly(birthDate)
	// The size is known, so reserve it once: append never has to reallocate.
	weeks := make([]Week, 0, s.TotalWeeks)

	for year := range targetYears {
		rowStart := birthdayInYear(birth, birth.Year()+year)
		nextBirthday := birthdayInYear(birth, birth.Year()+year+1)

		for w := range WeeksPerYear {
			start := rowStart.AddDate(0, 0, 7*w)
			end := start.AddDate(0, 0, 6)
			if w == WeeksPerYear-1 {
				end = nextBirthday.AddDate(0, 0, -1) // last week takes the leftover days
			}

			index := len(weeks) + 1
			weeks = append(weeks, Week{
				Index:      index,
				Year:       year,
				WeekOfYear: w + 1,
				Start:      start,
				End:        end,
				Status:     statusAt(index, s),
			})
		}
	}
	return weeks, nil
}

// statusAt returns the status of the cell at the 1-based index, read off the
// counts in s.
func statusAt(index int, s Summary) WeekStatus {
	switch {
	case index <= s.WeeksLived:
		return WeekPast
	case index == s.CurrentWeek:
		return WeekCurrent
	default:
		return WeekFuture
	}
}
