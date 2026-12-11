package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/revenue"
	"app/tests"
)

func TestDashboardAndCashierPagesRender(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertProp("summary", revenue.Summary{
			TodayTotal:        0,
			TodayCount:        0,
			WeekTotal:         0,
			MonthTotal:        0,
			PendingStageCount: 0,
		})

	client.Get("/kasir").
		AssertOK().
		AssertInertia("Cashier/Index")

	client.Get("/riwayat").
		AssertOK().
		AssertInertia("Transactions/Index")
}

func TestCreateTransactionNormalizesAutoCategorizesAndUpsertsStaging(t *testing.T) {
	client := tests.New(t)

	client.Post("/transactions", url.Values{
		"name":  {"  Pipa   PVC Rucika "},
		"size":  {"3/4 inch"},
		"unit":  {"Batang"},
		"qty":   {"1.5"},
		"price": {"45000"},
	}).
		AssertRedirect("/kasir").
		AssertValid()

	client.AssertDatabaseHas("transactions", db.Values{
		"name":     "Pipa PVC Rucika",
		"size":     `3/4"`,
		"unit":     "batang",
		"category": "Pipa & Fitting",
		"qty":      1.5,
		"price":    int64(45000),
		"subtotal": int64(67500),
	})

	client.AssertDatabaseHas("staging_items", db.Values{
		"normalized_name": "pipa pvc rucika",
		"normalized_size": `3/4"`,
		"normalized_unit": "batang",
		"category":        "Pipa & Fitting",
		"latest_price":    int64(45000),
		"sync_status":     models.SyncStatusPending,
	})
}

func TestStagingDeduplicatesAndTransitionsSyncStatus(t *testing.T) {
	client := tests.New(t)

	// First sale creates a new staging item.
	client.Post("/transactions", url.Values{
		"name":  {"Besi Hollow Galvanis"},
		"size":  {"4 X 4"},
		"unit":  {"batang"},
		"qty":   {"2"},
		"price": {"95000"},
	}).AssertRedirect("/kasir")

	// Mark the staging item as synced (simulating a CSV export in Phase 3).
	staging, err := model.Query[models.StagingItem]().
		WhereEq("normalized_name", "besi hollow galvanis").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &staging, db.Values{
		"sync_status": models.SyncStatusSynced,
	}); err != nil {
		t.Fatal(err)
	}

	// Second sale with size formatting variation and SAME price stays synced without duplicating rows.
	client.Post("/transactions", url.Values{
		"name":  {"besi hollow galvanis"},
		"size":  {"4X4"},
		"unit":  {"Batang"},
		"qty":   {"1"},
		"price": {"95000"},
	}).AssertRedirect("/kasir")

	client.AssertDatabaseCount("staging_items", 1)
	client.AssertDatabaseHas("staging_items", db.Values{
		"id":           staging.ID,
		"latest_price": int64(95000),
		"sync_status":  models.SyncStatusSynced,
	})

	// Third sale with a NEW price moves sync_status back to pending.
	client.Post("/transactions", url.Values{
		"name":  {"Besi Hollow Galvanis"},
		"size":  {"4x4"},
		"unit":  {"batang"},
		"qty":   {"1"},
		"price": {"102000"},
	}).AssertRedirect("/kasir")

	client.AssertDatabaseCount("staging_items", 1)
	client.AssertDatabaseHas("staging_items", db.Values{
		"id":           staging.ID,
		"latest_price": int64(102000),
		"sync_status":  models.SyncStatusPending,
	})
}

func TestCreateTransactionRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)

	client.From("/").
		Post("/transactions", url.Values{
			"name":  {"   "},
			"qty":   {"0"},
			"price": {"0"},
		}).
		AssertRedirectBack().
		AssertInvalid("name", "qty", "price")

	client.AssertDatabaseCount("transactions", 0)
	client.AssertDatabaseCount("staging_items", 0)
}

func TestUpdateAndDeleteTransactionResyncsStagingPrice(t *testing.T) {
	client := tests.New(t)

	// Older sale at 50,000
	client.Post("/transactions", url.Values{
		"name":  {"Semen Gresik"},
		"size":  {"40kg"},
		"unit":  {"sak"},
		"qty":   {"2"},
		"price": {"50000"},
	}).AssertRedirect("/kasir")

	client.Travel(1 * time.Minute)

	// Newer sale at 54,000
	client.Post("/transactions", url.Values{
		"name":  {"Semen Gresik"},
		"size":  {"40kg"},
		"unit":  {"sak"},
		"qty":   {"1"},
		"price": {"54000"},
	}).AssertRedirect("/kasir")

	txs, err := model.Query[models.Transaction]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(txs) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(txs))
	}
	newerTx := txs[1]

	// Update newer transaction's price to 55,000 and qty to 2 -> subtotal 110,000, staging latest_price 55,000.
	client.From("/").
		Put(fmt.Sprintf("/transactions/%d", newerTx.ID), url.Values{
			"name":     {"Semen Gresik"},
			"size":     {"40kg"},
			"unit":     {"sak"},
			"category": {"Semen & Material Dasar"},
			"qty":      {"2"},
			"price":    {"55000"},
		}).
		AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("transactions", db.Values{
		"id":       newerTx.ID,
		"price":    int64(55000),
		"subtotal": int64(110000),
	})
	client.AssertDatabaseHas("staging_items", db.Values{
		"normalized_name": "semen gresik",
		"latest_price":    int64(55000),
	})

	// Delete (void) the newer transaction -> staging latest_price rolls back to older active transaction (50,000).
	client.From("/").
		Delete(fmt.Sprintf("/transactions/%d", newerTx.ID)).
		AssertRedirectBack()

	client.AssertDatabaseCount("transactions", 1)
	client.AssertDatabaseHas("staging_items", db.Values{
		"normalized_name": "semen gresik",
		"latest_price":    int64(50000),
	})
}

func TestRevenueSummaryUsesWIBBoundaries(t *testing.T) {
	client := tests.New(t)
	wib := revenue.WIB()

	// Last month (Nov 30 2026 10:00 WIB) -> only counts in nothing of Dec, let's verify!
	client.TravelTo(time.Date(2026, 11, 30, 10, 0, 0, 0, wib))
	client.Post("/transactions", url.Values{
		"name":  {"Cat Avitex"},
		"qty":   {"1"},
		"price": {"100000"},
	}).AssertRedirect("/kasir")

	// Dec 2 2026 (earlier week in December) -> counts in MonthTotal only.
	client.TravelTo(time.Date(2026, 12, 2, 14, 0, 0, 0, wib))
	client.Post("/transactions", url.Values{
		"name":  {"Kuas Eterna"},
		"qty":   {"1"},
		"price": {"20000"},
	}).AssertRedirect("/kasir")

	// Dec 10 2026 23:55 WIB (Thursday night) -> counts in WeekTotal & MonthTotal, NOT TodayTotal on Dec 11.
	client.TravelTo(time.Date(2026, 12, 10, 23, 55, 0, 0, wib))
	client.Post("/transactions", url.Values{
		"name":  {"Paku 7cm"},
		"qty":   {"1"},
		"price": {"30000"},
	}).AssertRedirect("/kasir")

	// Dec 11 2026 00:05 WIB (Friday just after midnight WIB) -> counts in TodayTotal, WeekTotal, MonthTotal.
	client.TravelTo(time.Date(2026, 12, 11, 0, 5, 0, 0, wib))
	client.Post("/transactions", url.Values{
		"name":  {"Lem Fox"},
		"qty":   {"2"},
		"price": {"15000"},
	}).AssertRedirect("/kasir")

	client.Get("/").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertProp("summary", revenue.Summary{
			TodayTotal:        30000,
			TodayCount:        1,
			WeekTotal:         60000,
			MonthTotal:        80000,
			PendingStageCount: 4,
		})
}
