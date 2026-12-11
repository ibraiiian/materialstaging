package cashier

import (
	"context"
	"math"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/categorizer"
	"app/services/normalizer"
)

// DefaultUnits lists common building-store units shown as quick picks in the cashier form.
var DefaultUnits = []string{
	"pcs",
	"batang",
	"meter",
	"kg",
	"sak",
	"kaleng",
	"pail",
	"kotak",
	"dus",
	"lembar",
	"roll",
	"set",
	"m3",
	"liter",
}

// TransactionInput represents normalized-ready cashier input for creating or updating a transaction.
type TransactionInput struct {
	Name     string
	Size     string
	Unit     string
	Category string
	Qty      float64
	Price    int64
}

// CalculateSubtotal returns rounded whole-Rupiah subtotal for qty * price.
func CalculateSubtotal(qty float64, price int64) int64 {
	return int64(math.Round(qty * float64(price)))
}

// ResolveCategory uses a valid manual category when provided, or auto-detects from the item name.
func ResolveCategory(name, requested string) string {
	trimmed := strings.TrimSpace(requested)
	if trimmed != "" && categorizer.IsValid(trimmed) {
		return trimmed
	}
	return categorizer.Detect(name)
}

// CreateTransaction saves a transaction and atomically upserts its deduplicated StagingItem.
func CreateTransaction(ctx context.Context, input TransactionInput) (models.Transaction, error) {
	norm := normalizer.NormalizeItem(input.Name, input.Size, input.Unit)
	category := ResolveCategory(norm.Name, input.Category)
	subtotal := CalculateSubtotal(input.Qty, input.Price)
	now := date.Now(ctx).UTC()

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Transaction, error) {
		staging, err := upsertStagingItem(ctx, norm, category, input.Price, now)
		if err != nil {
			return models.Transaction{}, err
		}

		stagingID := staging.ID
		tx := models.Transaction{
			StagingItemID: &stagingID,
			Name:          norm.Name,
			Size:          norm.Size,
			Unit:          norm.Unit,
			Category:      category,
			Qty:           input.Qty,
			Price:         input.Price,
			Subtotal:      subtotal,
		}
		if err := model.Create(ctx, &tx); err != nil {
			return models.Transaction{}, err
		}

		return tx, nil
	})
}

// UpdateTransaction updates a transaction and resynchronizes affected staging latest_price values.
func UpdateTransaction(ctx context.Context, tx *models.Transaction, input TransactionInput) (models.Transaction, error) {
	norm := normalizer.NormalizeItem(input.Name, input.Size, input.Unit)
	category := ResolveCategory(norm.Name, input.Category)
	subtotal := CalculateSubtotal(input.Qty, input.Price)
	now := date.Now(ctx).UTC()

	return db.TransactionValue(ctx, func(ctx context.Context) (models.Transaction, error) {
		oldStagingID := tx.StagingItemID

		targetStaging, err := findOrCreateStagingForUpdate(ctx, norm, category, input.Price, now)
		if err != nil {
			return models.Transaction{}, err
		}

		newStagingID := targetStaging.ID
		if err := model.Update(ctx, tx, db.Values{
			"staging_item_id": &newStagingID,
			"name":            norm.Name,
			"size":            norm.Size,
			"unit":            norm.Unit,
			"category":        category,
			"qty":             input.Qty,
			"price":           input.Price,
			"subtotal":        subtotal,
			"updated_at":      now,
		}); err != nil {
			return models.Transaction{}, err
		}

		if oldStagingID != nil && *oldStagingID != newStagingID {
			if err := resyncStagingFromLatestTx(ctx, *oldStagingID, nil, now); err != nil {
				return models.Transaction{}, err
			}
		}

		if err := resyncStagingFromLatestTx(ctx, newStagingID, &norm, now); err != nil {
			return models.Transaction{}, err
		}

		return *tx, nil
	})
}

// DeleteTransaction voids a transaction and resynchronizes latest_price on its staging item if needed.
func DeleteTransaction(ctx context.Context, tx *models.Transaction) error {
	now := date.Now(ctx).UTC()

	return db.Transaction(ctx, func(ctx context.Context) error {
		stagingID := tx.StagingItemID

		if err := model.Delete(ctx, tx); err != nil {
			return err
		}

		if stagingID != nil {
			if err := resyncStagingFromLatestTx(ctx, *stagingID, nil, now); err != nil {
				return err
			}
		}

		return nil
	})
}

func upsertStagingItem(ctx context.Context, norm normalizer.ItemNormalized, category string, price int64, now any) (models.StagingItem, error) {
	existing, err := findStagingByNormalized(ctx, norm)
	if err != nil && !db.IsNotFound(err) {
		return models.StagingItem{}, err
	}

	if db.IsNotFound(err) {
		item := models.StagingItem{
			Name:           norm.Name,
			Size:           norm.Size,
			Unit:           norm.Unit,
			NormalizedName: norm.NormalizedName,
			NormalizedSize: norm.NormalizedSize,
			NormalizedUnit: norm.NormalizedUnit,
			Category:       category,
			LatestPrice:    price,
			SyncStatus:     models.SyncStatusPending,
		}
		if err := model.Create(ctx, &item); err != nil {
			return models.StagingItem{}, err
		}
		return item, nil
	}

	nextStatus := existing.SyncStatus
	if existing.LatestPrice != price || existing.SyncStatus == models.SyncStatusPending {
		nextStatus = models.SyncStatusPending
	}

	if err := model.Update(ctx, &existing, db.Values{
		"name":         norm.Name,
		"size":         norm.Size,
		"unit":         norm.Unit,
		"category":     category,
		"latest_price": price,
		"sync_status":  nextStatus,
		"updated_at":   now,
	}); err != nil {
		return models.StagingItem{}, err
	}

	return existing, nil
}

func findOrCreateStagingForUpdate(ctx context.Context, norm normalizer.ItemNormalized, category string, price int64, now any) (models.StagingItem, error) {
	existing, err := findStagingByNormalized(ctx, norm)
	if err != nil && !db.IsNotFound(err) {
		return models.StagingItem{}, err
	}

	if db.IsNotFound(err) {
		item := models.StagingItem{
			Name:           norm.Name,
			Size:           norm.Size,
			Unit:           norm.Unit,
			NormalizedName: norm.NormalizedName,
			NormalizedSize: norm.NormalizedSize,
			NormalizedUnit: norm.NormalizedUnit,
			Category:       category,
			LatestPrice:    price,
			SyncStatus:     models.SyncStatusPending,
		}
		if err := model.Create(ctx, &item); err != nil {
			return models.StagingItem{}, err
		}
		return item, nil
	}

	return existing, nil
}

func resyncStagingFromLatestTx(ctx context.Context, stagingID int64, norm *normalizer.ItemNormalized, now any) error {
	staging, err := model.Find[models.StagingItem](ctx, stagingID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}
		return err
	}

	latestTx, err := model.Query[models.Transaction]().
		WhereEq("staging_item_id", stagingID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}
		return err
	}

	values := db.Values{
		"category":   latestTx.Category,
		"updated_at": now,
	}
	if norm != nil {
		values["name"] = norm.Name
		values["size"] = norm.Size
		values["unit"] = norm.Unit
	}

	if staging.LatestPrice != latestTx.Price {
		values["latest_price"] = latestTx.Price
		values["sync_status"] = models.SyncStatusPending
	}

	return model.Update(ctx, &staging, values)
}

func findStagingByNormalized(ctx context.Context, norm normalizer.ItemNormalized) (models.StagingItem, error) {
	return model.Query[models.StagingItem]().
		WhereEq("normalized_name", norm.NormalizedName).
		WhereEq("normalized_size", norm.NormalizedSize).
		WhereEq("normalized_unit", norm.NormalizedUnit).
		First(ctx)
}
