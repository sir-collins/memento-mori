package life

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
