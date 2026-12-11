package staging

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/cashier"
	"app/services/categorizer"
)

type IndexFilters struct {
	Status   string `json:"status"`
	Category string `json:"category"`
	Search   string `json:"search"`
}

func (f *IndexFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("all", models.SyncStatusPending, models.SyncStatusSynced)),
		rule.Field(&f.Category, rule.Max(100)),
		rule.Field(&f.Search, rule.Max(100)),
	)
}

type StagingStats struct {
	TotalCount   int `json:"total_count"`
	PendingCount int `json:"pending_count"`
	SyncedCount  int `json:"synced_count"`
}

// Index renders the master staging management page with status/category/search filters.
func Index(r *web.Request) *web.Response {
	filters := IndexFilters{Status: "all"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if filters.Status == "" {
		filters.Status = "all"
	}

	query := model.Query[models.StagingItem]()

	if filters.Status == models.SyncStatusPending || filters.Status == models.SyncStatusSynced {
		query = query.WhereEq("sync_status", filters.Status)
	}

	if cat := strings.TrimSpace(filters.Category); cat != "" && cat != "all" {
		query = query.WhereEq("category", cat)
	}

	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.StagingItem]) *model.Builder[models.StagingItem] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("size", pattern, false).
				OrWhereLike("unit", pattern, false).
				OrWhereLike("category", pattern, false)
		})
	}

	items, err := query.
		OrderByRaw("CASE WHEN sync_status = ? THEN 0 ELSE 1 END", models.SyncStatusPending).
		OrderByDesc("updated_at").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	totalCount, err := db.Table("staging_items").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	pendingCount, err := db.Table("staging_items").WhereEq("sync_status", models.SyncStatusPending).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	syncedCount, err := db.Table("staging_items").WhereEq("sync_status", models.SyncStatusSynced).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staging/Index", inertia.Props{
		"items": items,
		"stats": StagingStats{
			TotalCount:   totalCount,
			PendingCount: pendingCount,
			SyncedCount:  syncedCount,
		},
		"categories":   categorizer.Categories,
		"defaultUnits": cashier.DefaultUnits,
		"filters":      filters,
	})
}
