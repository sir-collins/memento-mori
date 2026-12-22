package life

import (
	"errors"
	"testing"
	"time"
)

// TestBuildWeeksProperties checks rules every grid must follow, for several
// lives: right size, no gaps in time, rows on birthdays, week lengths, and
// agreement with BuildSummary.
func TestBuildWeeksProperties(t *testing.T) {
	cases := []struct {
		name   string
		birth  time.Time
		now    time.Time
		target int
	}{
		{"ordinary birthday, mid-row", utcDate(1990, time.March, 14), utcDate(2026, time.December, 22), 80},
		{"29 Feb birthday", utcDate(2000, time.February, 29), utcDate(2026, time.December, 22), 90},
		{"today in a long week 52", utcDate(1990, time.March, 14), utcDate(1991, time.March, 13), 80},
		{"one-year grid on the day of birth", utcDate(2026, time.December, 22), utcDate(2026, time.December, 22), 1},
		{"maximum target", utcDate(1990, time.March, 14), utcDate(2026, time.December, 22), MaxTargetYears},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			weeks, err := BuildWeeks(tc.birth, tc.now, tc.target)
			if err != nil {
				t.Fatalf("BuildWeeks returned error: %v", err)
			}
			s, _ := BuildSummary(tc.birth, tc.now, tc.target)

			checkGridShape(t, weeks, tc.birth, tc.target)
			checkGridMatchesSummary(t, weeks, s, dateOnly(tc.now))
		})
	}
}

// checkGridShape asserts the size, ordering and dates of a grid.
func checkGridShape(t *testing.T, weeks []Week, birth time.Time, target int) {
	t.Helper()

	if want := target * WeeksPerYear; len(weeks) != want {
		t.Fatalf("len(weeks) = %d, want %d", len(weeks), want)
	}
	if !weeks[0].Start.Equal(birth) {
		t.Errorf("first week starts %v, want the birthdate %v", weeks[0].Start, birth)
	}

	for i, w := range weeks {
		if w.Index != i+1 {
			t.Fatalf("weeks[%d].Index = %d, want %d", i, w.Index, i+1)
		}
		if i > 0 {
			if prev := weeks[i-1]; daysBetween(prev.End, w.Start) != 1 {
				t.Fatalf("gap or overlap between week %d (ends %v) and week %d (starts %v)",
					prev.Index, prev.End, w.Index, w.Start)
			}
		}

		if w.WeekOfYear == 1 {
			if want := birthdayInYear(birth, birth.Year()+w.Year); !w.Start.Equal(want) {
				t.Errorf("row %d starts %v, want the birthday %v", w.Year, w.Start, want)
			}
		}

		length := daysBetween(w.Start, w.End) + 1 // End is inclusive
		switch {
		case w.WeekOfYear < WeeksPerYear && length != 7:
			t.Errorf("week %d (row %d, week %d) lasts %d days, want 7", w.Index, w.Year, w.WeekOfYear, length)
		case w.WeekOfYear == WeeksPerYear && (length < 8 || length > 9):
			t.Errorf("week %d (last of row %d) lasts %d days, want 8 or 9", w.Index, w.Year, length)
		}
	}
}

// checkGridMatchesSummary asserts the statuses agree with the counter, and
// that the current cell's date range contains today.
func checkGridMatchesSummary(t *testing.T, weeks []Week, s Summary, today time.Time) {
	t.Helper()

	var past, current int
	for _, w := range weeks {
		switch w.Status {
		case WeekPast:
			past++
		case WeekCurrent:
			current++
			if today.Before(w.Start) || today.After(w.End) {
				t.Errorf("current week %d covers %v–%v, which does not contain today %v",
					w.Index, w.Start, w.End, today)
			}
		}
	}

	if past != s.WeeksLived {
		t.Errorf("%d past cells, but WeeksLived = %d", past, s.WeeksLived)
	}
	wantCurrent := 0
	if s.CurrentWeek > 0 {
		wantCurrent = 1
	}
	if current != wantCurrent {
		t.Errorf("%d current cells, want %d", current, wantCurrent)
	}
}

func TestBuildWeeksLeapDayRow(t *testing.T) {
	// Born 29 Feb 2000. Row 3 runs from 28 Feb 2003 to 28 Feb 2004: 366 days,
	// because the next birthday moves to 29 Feb. So its week 52 lasts 9 days.
	weeks, err := BuildWeeks(utcDate(2000, time.February, 29), utcDate(2026, time.December, 22), 80)
	if err != nil {
		t.Fatalf("BuildWeeks returned error: %v", err)
	}

	got := weeks[3*WeeksPerYear+WeeksPerYear-1] // row 3, week 52
	want := Week{
		Index:      4 * WeeksPerYear,
		Year:       3,
		WeekOfYear: 52,
		Start:      utcDate(2004, time.February, 20),
		End:        utcDate(2004, time.February, 28),
		Status:     WeekPast,
	}
	if got != want {
		t.Errorf("row 3, week 52\n got  %+v\n want %+v", got, want)
	}
}

func TestBuildWeeksClamping(t *testing.T) {
	birth := utcDate(1990, time.March, 14)

	cases := []struct {
		name string
		now  time.Time
		want WeekStatus
	}{
		{"before birth: all future", utcDate(1989, time.January, 1), WeekFuture},
		{"past the target: all past", utcDate(2100, time.January, 1), WeekPast},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			weeks, err := BuildWeeks(birth, tc.now, 80)
			if err != nil {
				t.Fatalf("BuildWeeks returned error: %v", err)
			}
			for _, w := range weeks {
				if w.Status != tc.want {
					t.Fatalf("week %d has status %q, want every week %q", w.Index, w.Status, tc.want)
				}
			}
		})
	}
}

func TestBuildWeeksRejectsInvalidTarget(t *testing.T) {
	weeks, err := BuildWeeks(utcDate(1990, time.March, 14), utcDate(2026, time.December, 22), 0)
	if !errors.Is(err, ErrInvalidTargetYears) {
		t.Errorf("err = %v, want ErrInvalidTargetYears", err)
	}
	if weeks != nil {
		t.Errorf("got %d weeks, want a nil slice", len(weeks))
	}
}
