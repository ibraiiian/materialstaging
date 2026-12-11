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
	wantWeek := time.Date(2026, 12, 7, 0, 0, 0, 0, WIB()) // Monday Dec 7, 2026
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

func TestPeriodBoundsSundayWIB(t *testing.T) {
	// 2026-12-13 23:45 WIB is Sunday night; Monday start must still be Dec 7.
	sundayNight := time.Date(2026, 12, 13, 23, 45, 0, 0, WIB())
	bounds := PeriodBounds(sundayNight)

	wantWeek := time.Date(2026, 12, 7, 0, 0, 0, 0, WIB())
	if !bounds.WeekStart.Equal(wantWeek) {
		t.Fatalf("WeekStart on Sunday = %v, want %v", bounds.WeekStart, wantWeek)
	}
}
