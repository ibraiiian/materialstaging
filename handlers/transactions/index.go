package transactions

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/cashier"
	"app/services/categorizer"
	"app/services/revenue"
)

type IndexFilters struct {
	Date   string `json:"date"`
	Search string `json:"search"`
}

func (f *IndexFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Date, rule.Max(20)),
		rule.Field(&f.Search, rule.Max(100)),
	)
}

type StagingSuggestion struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Size        string `json:"size"`
	Unit        string `json:"unit"`
	Category    string `json:"category"`
	LatestPrice int64  `json:"latest_price"`
}

// Index renders the fast-cashier entry page, real-time WIB revenue cards, and transaction log.
func Index(r *web.Request) *web.Response {
	todayWIB := date.Now(r).In(revenue.WIB()).Format("2006-01-02")
	filters := IndexFilters{Date: todayWIB}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	summary, err := revenue.GetSummary(r)
	if err != nil {
		return web.Fail(err)
	}

	txQuery := model.Query[models.Transaction]()

	trimmedDate := strings.TrimSpace(filters.Date)
	if trimmedDate == "" {
		trimmedDate = todayWIB
		filters.Date = todayWIB
	}

	if trimmedDate != "all" {
		if startUTC, endUTC, err := revenue.DayRangeUTC(trimmedDate); err == nil {
			txQuery = txQuery.WhereGe("created_at", startUTC).WhereLt("created_at", endUTC)
		}
	}

	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		txQuery = txQuery.WhereGroup(func(q *model.Builder[models.Transaction]) *model.Builder[models.Transaction] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("size", pattern, false).
				OrWhereLike("category", pattern, false)
		})
	}

	transactions, err := txQuery.
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	suggestions, err := db.Table("staging_items").
		Select("id", "name", "size", "unit", "category", "latest_price").
		OrderByDesc("updated_at").
		OrderBy("name").
		Get[StagingSuggestion](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Cashier/Index", inertia.Props{
		"summary":            summary,
		"transactions":       transactions,
		"stagingSuggestions": suggestions,
		"categories":         categorizer.Categories,
		"defaultUnits":       cashier.DefaultUnits,
		"filters":            filters,
		"todayWIB":           todayWIB,
	})
}
