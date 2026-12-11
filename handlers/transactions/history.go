package transactions

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/cashier"
	"app/services/categorizer"
	"app/services/revenue"
)

// History renders the dedicated Riwayat Transaksi page with date and search filtering.
func History(r *web.Request) *web.Response {
	todayWIB := date.Now(r).In(revenue.WIB()).Format("2006-01-02")
	filters := IndexFilters{Date: "all"}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	if strings.TrimSpace(filters.Date) == "" {
		filters.Date = "all"
	}

	summary, err := revenue.GetSummary(r)
	if err != nil {
		return web.Fail(err)
	}

	txQuery := model.Query[models.Transaction]()

	if filters.Date != "all" {
		if startUTC, endUTC, err := revenue.DayRangeUTC(filters.Date); err == nil {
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
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var filteredTotal int64
	for _, tx := range transactions {
		filteredTotal += tx.Subtotal
	}

	return inertia.Render("Transactions/Index", inertia.Props{
		"summary":       summary,
		"transactions":  transactions,
		"filteredTotal": filteredTotal,
		"categories":    categorizer.Categories,
		"defaultUnits":  cashier.DefaultUnits,
		"filters":       filters,
		"todayWIB":      todayWIB,
	})
}
