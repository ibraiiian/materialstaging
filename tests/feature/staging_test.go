package feature_test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestStagingPageRendersAndFiltersByStatus(t *testing.T) {
	client := tests.New(t)

	client.Post("/transactions", url.Values{
		"name":  {"Pipa PVC Rucika"},
		"size":  {"3/4 inch"},
		"unit":  {"batang"},
		"qty":   {"1"},
		"price": {"45000"},
	}).AssertRedirect("/kasir")

	client.Post("/transactions", url.Values{
		"name":  {"Semen Tiga Roda"},
		"size":  {"50kg"},
		"unit":  {"sak"},
		"qty":   {"1"},
		"price": {"68000"},
	}).AssertRedirect("/kasir")

	// Mark Semen Tiga Roda as synced.
	semen, err := model.Query[models.StagingItem]().
		WhereEq("normalized_name", "semen tiga roda").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &semen, db.Values{
		"sync_status": models.SyncStatusSynced,
	}); err != nil {
		t.Fatal(err)
	}

	client.Get("/staging").
		AssertOK().
		AssertInertia("Staging/Index").
		AssertProp("stats", map[string]any{
			"total_count":   2,
			"pending_count": 1,
			"synced_count":  1,
		})

	items := client.Get("/staging?status=pending&search=pipa").
		AssertOK().
		AssertInertia("Staging/Index").
		Prop[[]models.StagingItem]("items")
	if len(items) != 1 || items[0].Name != "Pipa PVC Rucika" {
		t.Fatalf("expected 1 pending item Pipa PVC Rucika, got %+v", items)
	}
}

func TestUpdateStagingItemDetectsDuplicateNormalizedKey(t *testing.T) {
	client := tests.New(t)

	client.Post("/transactions", url.Values{
		"name":  {"Besi Hollow"},
		"size":  {"4x4"},
		"unit":  {"batang"},
		"qty":   {"1"},
		"price": {"90000"},
	}).AssertRedirect("/kasir")

	client.Post("/transactions", url.Values{
		"name":  {"Besi Hollow"},
		"size":  {"2x4"},
		"unit":  {"batang"},
		"qty":   {"1"},
		"price": {"70000"},
	}).AssertRedirect("/kasir")

	item2x4, err := model.Query[models.StagingItem]().
		WhereEq("normalized_size", "2x4").
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Attempt to rename 2x4 into 4X4 (duplicate of first item) -> validation error on name.
	client.From("/staging").
		Put(fmt.Sprintf("/staging/%d", item2x4.ID), url.Values{
			"name":         {"Besi Hollow"},
			"size":         {"4X4"},
			"unit":         {"batang"},
			"category":     {"Besi & Baja"},
			"latest_price": {"75000"},
		}).
		AssertRedirectBack().
		AssertInvalid("name")

	// Valid edit to 3x3 succeeds and sets pending.
	client.From("/staging").
		Put(fmt.Sprintf("/staging/%d", item2x4.ID), url.Values{
			"name":         {"Besi Hollow"},
			"size":         {"3X3"},
			"unit":         {"batang"},
			"category":     {"Besi & Baja"},
			"latest_price": {"75000"},
		}).
		AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("staging_items", db.Values{
		"id":              item2x4.ID,
		"normalized_size": "3x3",
		"latest_price":    int64(75000),
		"sync_status":     models.SyncStatusPending,
	})
}

func TestDeleteStagingItemPreservesTransactionHistory(t *testing.T) {
	client := tests.New(t)

	client.Post("/transactions", url.Values{
		"name":  {"Kuas Eterna"},
		"size":  {"2 inch"},
		"unit":  {"pcs"},
		"qty":   {"2"},
		"price": {"15000"},
	}).AssertRedirect("/kasir")

	item, err := model.Query[models.StagingItem]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.From("/staging").
		Delete(fmt.Sprintf("/staging/%d", item.ID)).
		AssertRedirectBack()

	client.AssertDatabaseCount("staging_items", 0)
	client.AssertDatabaseCount("transactions", 1)

	tx, err := model.Query[models.Transaction]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if tx.StagingItemID != nil {
		t.Fatalf("expected transaction staging_item_id to be NULL after delete, got %v", *tx.StagingItemID)
	}
	if tx.Subtotal != 30000 {
		t.Fatalf("expected transaction subtotal 30000 preserved, got %d", tx.Subtotal)
	}
}

func TestResetStatusAndExportCSVPendingAndAll(t *testing.T) {
	client := tests.New(t)

	client.Post("/transactions", url.Values{
		"name":  {"Pipa PVC Rucika"},
		"size":  {"3/4 inch"},
		"unit":  {"batang"},
		"qty":   {"1"},
		"price": {"45000"},
	}).AssertRedirect("/kasir")

	// Export pending CSV -> marks item as synced.
	res := client.From("/staging").
		Post("/staging/export", url.Values{
			"mode": {"pending"},
		}).
		AssertOK().
		AssertHeaderContains("Content-Type", "text/csv").
		AssertHeaderContains("Content-Disposition", "attachment")

	raw := []byte(res.Body)
	bom := []byte{0xEF, 0xBB, 0xBF}
	if !bytes.HasPrefix(raw, bom) {
		t.Fatal("expected UTF-8 BOM prefix on exported CSV")
	}
	rows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(raw, bom))).ReadAll()
	if err != nil {
		t.Fatalf("invalid CSV output: %v", err)
	}
	if len(rows) != 2 || rows[1][0] != "Pipa PVC Rucika" || rows[1][1] != `3/4"` || rows[1][4] != "45000" {
		t.Fatalf("unexpected CSV rows: %+v", rows)
	}

	item, err := model.Query[models.StagingItem]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if item.SyncStatus != models.SyncStatusSynced || item.LastExportedAt == nil {
		t.Fatalf("expected item to be synced with last_exported_at set, got status=%q exported=%v", item.SyncStatus, item.LastExportedAt)
	}

	// Exporting pending again when empty redirects back without downloading a file.
	client.From("/staging").
		Post("/staging/export", url.Values{
			"mode": {"pending"},
		}).
		AssertRedirectBack()

	// Re-export all works even when 0 pending items, and keeps item synced.
	allRes := client.From("/staging").
		Post("/staging/export", url.Values{
			"mode": {"all"},
		}).
		AssertOK()
	allRows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix([]byte(allRes.Body), bom))).ReadAll()
	if err != nil || len(allRows) != 2 {
		t.Fatalf("expected 2 rows on re-export all, got %+v (err=%v)", allRows, err)
	}

	// Reset status moves synced -> pending.
	client.From("/staging").
		Post(fmt.Sprintf("/staging/%d/reset-status", item.ID), url.Values{}).
		AssertRedirectBack()

	client.AssertDatabaseHas("staging_items", db.Values{
		"id":          item.ID,
		"sync_status": models.SyncStatusPending,
	})
}
