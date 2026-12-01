package life

import "time"

// day is the length of every UTC day. UTC has no daylight saving, so once
// two values are both UTC midnight their difference is an exact multiple of it.
const day = 24 * time.Hour

// dateOnly keeps the calendar date t has in its own location and returns it
// as midnight UTC. Every date inside this package uses that form.
//
// It reads the date before converting. t.UTC().Truncate(day) would be wrong:
// 01:00 on 1 December in Nairobi is still 30 November in UTC.
func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// daysBetween returns the number of whole calendar days from a to b. The
// result is negative when b is before a. Both are passed through dateOnly
// first, so the division is exact even across a daylight-saving change.
func daysBetween(a, b time.Time) int {
	return int(dateOnly(b).Sub(dateOnly(a)) / day)
}

// birthdayInYear returns the birthday of someone born on birth, in the given
// year, as midnight UTC.
//
// A 29 February birthday falls on 28 February in years without a leap day.
// That is a decision, not a default: time.AddDate would roll over to 1 March.
func birthdayInYear(birth time.Time, year int) time.Time {
	_, m, d := birth.Date()
	if m == time.February && d == 29 && !isLeapYear(year) {
		d = 28
	}
	return time.Date(year, m, d, 0, 0, 0, 0, time.UTC)
}

// isLeapYear reports whether year has a 29 February in the Gregorian
// calendar: every fourth year, except centuries not divisible by 400.
func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
