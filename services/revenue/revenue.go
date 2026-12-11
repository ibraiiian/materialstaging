package revenue

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

var wibLocation = loadWIB()

func loadWIB() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

// WIB returns the Asia/Jakarta location used for all store period calculations.
func WIB() *time.Location {
	return wibLocation
}

// Bounds holds the start instants (in WIB) for today, this week (Monday), and this month.
type Bounds struct {
	DayStart   time.Time
	WeekStart  time.Time
	MonthStart time.Time
}

// Summary holds real-time revenue metrics in WIB and pending staging item count.
type Summary struct {
	TodayTotal        int64 `json:"today_total"`
	TodayCount        int   `json:"today_count"`
	WeekTotal         int64 `json:"week_total"`
	MonthTotal        int64 `json:"month_total"`
	PendingStageCount int   `json:"pending_stage_count"`
}

// PeriodBounds computes the start of day, week (Monday 00:00 WIB), and month (day 1 00:00 WIB).
func PeriodBounds(now time.Time) Bounds {
	wib := now.In(wibLocation)
	dayStart := time.Date(wib.Year(), wib.Month(), wib.Day(), 0, 0, 0, 0, wibLocation)

	// Convert Go's Sunday=0..Saturday=6 into days elapsed since Monday.
	daysSinceMonday := (int(wib.Weekday()) + 6) % 7
	weekStart := dayStart.AddDate(0, 0, -daysSinceMonday)
	monthStart := time.Date(wib.Year(), wib.Month(), 1, 0, 0, 0, 0, wibLocation)

	return Bounds{
		DayStart:   dayStart,
		WeekStart:  weekStart,
		MonthStart: monthStart,
	}
}

// DayRangeUTC returns the UTC [start, end) range covering a specific WIB calendar date (YYYY-MM-DD).
func DayRangeUTC(dateStr string) (time.Time, time.Time, error) {
	parsed, err := time.ParseInLocation("2006-01-02", dateStr, wibLocation)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, wibLocation)
	end := start.AddDate(0, 0, 1)
	return start.UTC(), end.UTC(), nil
}

// GetSummary queries today's, this week's, and this month's revenue in WIB plus pending staging count.
func GetSummary(ctx context.Context) (Summary, error) {
	bounds := PeriodBounds(date.Now(ctx))

	dayStartUTC := bounds.DayStart.UTC()
	weekStartUTC := bounds.WeekStart.UTC()
	monthStartUTC := bounds.MonthStart.UTC()

	todayTotal, err := db.Table("transactions").WhereGe("created_at", dayStartUTC).Sum[int64](ctx, "subtotal")
	if err != nil {
		return Summary{}, err
	}

	todayCount, err := db.Table("transactions").WhereGe("created_at", dayStartUTC).Count(ctx)
	if err != nil {
		return Summary{}, err
	}

	weekTotal, err := db.Table("transactions").WhereGe("created_at", weekStartUTC).Sum[int64](ctx, "subtotal")
	if err != nil {
		return Summary{}, err
	}

	monthTotal, err := db.Table("transactions").WhereGe("created_at", monthStartUTC).Sum[int64](ctx, "subtotal")
	if err != nil {
		return Summary{}, err
	}

	pendingCount, err := db.Table("staging_items").WhereEq("sync_status", models.SyncStatusPending).Count(ctx)
	if err != nil {
		return Summary{}, err
	}

	return Summary{
		TodayTotal:        todayTotal,
		TodayCount:        todayCount,
		WeekTotal:         weekTotal,
		MonthTotal:        monthTotal,
		PendingStageCount: pendingCount,
	}, nil
}
