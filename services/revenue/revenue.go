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

// DailyPoint represents a single WIB calendar day's revenue and transaction count.
type DailyPoint struct {
	Date  string `json:"date"`
	Label string `json:"label"`
	Total int64  `json:"total"`
	Count int    `json:"count"`
}

// CategoryStat represents revenue share for a product category in the current WIB month.
type CategoryStat struct {
	Category string `json:"category"`
	Total    int64  `json:"total"`
	Count    int    `json:"count"`
}

// GetDailyTrend returns revenue totals for the last N WIB days (oldest to newest).
func GetDailyTrend(ctx context.Context, days int) ([]DailyPoint, error) {
	if days <= 0 {
		days = 7
	}

	bounds := PeriodBounds(date.Now(ctx))
	startWIB := bounds.DayStart.AddDate(0, 0, -(days - 1))

	type txRow struct {
		Subtotal  int64     `json:"subtotal"`
		CreatedAt time.Time `json:"created_at"`
	}

	rows, err := db.Table("transactions").
		Select("subtotal", "created_at").
		WhereGe("created_at", startWIB.UTC()).
		Get[txRow](ctx)
	if err != nil {
		return nil, err
	}

	byDate := make(map[string]DailyPoint, days)
	for _, r := range rows {
		key := r.CreatedAt.In(wibLocation).Format("2006-01-02")
		pt := byDate[key]
		pt.Total += r.Subtotal
		pt.Count++
		byDate[key] = pt
	}

	dayNames := []string{"Min", "Sen", "Sel", "Rab", "Kam", "Jum", "Sab"}
	out := make([]DailyPoint, 0, days)
	for i := 0; i < days; i++ {
		d := startWIB.AddDate(0, 0, i)
		key := d.Format("2006-01-02")
		pt := byDate[key]
		pt.Date = key
		pt.Label = dayNames[d.Weekday()] + " " + d.Format("02/01")
		out = append(out, pt)
	}

	return out, nil
}

// GetCategoryBreakdown returns category revenue totals for the current WIB month, sorted descending.
func GetCategoryBreakdown(ctx context.Context) ([]CategoryStat, error) {
	bounds := PeriodBounds(date.Now(ctx))

	type catRow struct {
		Category string `json:"category"`
		Subtotal int64  `json:"subtotal"`
	}

	rows, err := db.Table("transactions").
		Select("category", "subtotal").
		WhereGe("created_at", bounds.MonthStart.UTC()).
		Get[catRow](ctx)
	if err != nil {
		return nil, err
	}

	grouped := make(map[string]*CategoryStat)
	for _, r := range rows {
		stat, ok := grouped[r.Category]
		if !ok {
			stat = &CategoryStat{Category: r.Category}
			grouped[r.Category] = stat
		}
		stat.Total += r.Subtotal
		stat.Count++
	}

	out := make([]CategoryStat, 0, len(grouped))
	for _, stat := range grouped {
		out = append(out, *stat)
	}

	// Sort descending by total revenue (insertion sort for small category count <= 9).
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Total > out[j-1].Total; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}

	return out, nil
}
