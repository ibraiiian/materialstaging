package revenue

import (
	"testing"
	"time"
)

func TestPeriodBoundsWIB(t *testing.T) {
	// 2026-12-11 is a Friday. 23:30 UTC on Dec 10 is 06:30 WIB on Dec 11.
	utcMoment := time.Date(2026, 12, 10, 23, 30, 0, 0, time.UTC)
	bounds := PeriodBounds(utcMoment)

	wantDay := time.Date(2026, 12, 11, 0, 0, 0, 0, WIB())
	wantWeek := time.Date(2026, 12, 5, 0, 0, 0, 0, WIB()) // 7-day rolling window Dec 5..Dec 11
	wantMonth := time.Date(2026, 12, 1, 0, 0, 0, 0, WIB())

	if !bounds.DayStart.Equal(wantDay) {
		t.Fatalf("DayStart = %v, want %v", bounds.DayStart, wantDay)
	}
	if !bounds.WeekStart.Equal(wantWeek) {
		t.Fatalf("WeekStart = %v, want %v", bounds.WeekStart, wantWeek)
	}
	if !bounds.MonthStart.Equal(wantMonth) {
		t.Fatalf("MonthStart = %v, want %v", bounds.MonthStart, wantMonth)
	}
}

func TestPeriodBoundsMondayWIB(t *testing.T) {
	// On Monday Dec 14, rolling 7-day window starts Tuesday Dec 8 so it stays distinct from Today.
	monday := time.Date(2026, 12, 14, 17, 30, 0, 0, WIB())
	bounds := PeriodBounds(monday)

	wantWeek := time.Date(2026, 12, 8, 0, 0, 0, 0, WIB())
	if !bounds.WeekStart.Equal(wantWeek) {
		t.Fatalf("WeekStart on Monday = %v, want %v", bounds.WeekStart, wantWeek)
	}
}
