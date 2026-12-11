package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/revenue"
)

type StagingOverview struct {
	TotalCount   int `json:"total_count"`
	PendingCount int `json:"pending_count"`
	SyncedCount  int `json:"synced_count"`
}

// Index renders the dedicated Dashboard Overview page with WIB revenue trends and staging status.
func Index(r *web.Request) *web.Response {
	summary, err := revenue.GetSummary(r)
	if err != nil {
		return web.Fail(err)
	}

	dailyTrend, err := revenue.GetDailyTrend(r, 7)
	if err != nil {
		return web.Fail(err)
	}

	categoryBreakdown, err := revenue.GetCategoryBreakdown(r)
	if err != nil {
		return web.Fail(err)
	}

	recentTransactions, err := model.Query[models.Transaction]().
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	totalStaging, err := db.Table("staging_items").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard/Index", inertia.Props{
		"summary":            summary,
		"dailyTrend":         dailyTrend,
		"categoryBreakdown":  categoryBreakdown,
		"recentTransactions": recentTransactions,
		"stagingOverview": StagingOverview{
			TotalCount:   totalStaging,
			PendingCount: summary.PendingStageCount,
			SyncedCount:  totalStaging - summary.PendingStageCount,
		},
	})
}
