package staging

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/cashier"
	"app/services/normalizer"
)

var ErrDuplicateStagingItem = errors.New("kombinasi nama barang, ukuran, dan satuan sudah ada di staging")

type UpdateInput struct {
	Name        string
	Size        string
	Unit        string
	Category    string
	LatestPrice int64
}

// UpdateItem edits a staging master item while enforcing normalized uniqueness.
func UpdateItem(ctx context.Context, item *models.StagingItem, input UpdateInput) (models.StagingItem, error) {
	norm := normalizer.NormalizeItem(input.Name, input.Size, input.Unit)
	category := cashier.ResolveCategory(norm.Name, input.Category)
	nowUTC := date.Now(ctx).UTC()

	conflict, err := model.Query[models.StagingItem]().
		WhereEq("normalized_name", norm.NormalizedName).
		WhereEq("normalized_size", norm.NormalizedSize).
		WhereEq("normalized_unit", norm.NormalizedUnit).
		WhereNe("id", item.ID).
		First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return models.StagingItem{}, err
	}
	if err == nil && conflict.ID != 0 {
		return models.StagingItem{}, ErrDuplicateStagingItem
	}

	nextStatus := item.SyncStatus
	if item.Name != norm.Name ||
		item.Size != norm.Size ||
		item.Unit != norm.Unit ||
		item.Category != category ||
		item.LatestPrice != input.LatestPrice {
		nextStatus = models.SyncStatusPending
	}

	if err := model.Update(ctx, item, db.Values{
		"name":            norm.Name,
		"size":            norm.Size,
		"unit":            norm.Unit,
		"normalized_name": norm.NormalizedName,
		"normalized_size": norm.NormalizedSize,
		"normalized_unit": norm.NormalizedUnit,
		"category":        category,
		"latest_price":    input.LatestPrice,
		"sync_status":     nextStatus,
		"updated_at":      nowUTC,
	}); err != nil {
		return models.StagingItem{}, err
	}

	return *item, nil
}

// ResetToPending marks a staging item back to pending so it is included in the next CSV export.
func ResetToPending(ctx context.Context, item *models.StagingItem) error {
	return model.Update(ctx, item, db.Values{
		"sync_status": models.SyncStatusPending,
		"updated_at":  date.Now(ctx).UTC(),
	})
}

// DeleteItem removes a staging item while leaving transaction revenue history intact.
func DeleteItem(ctx context.Context, item *models.StagingItem) error {
	return model.Delete(ctx, item)
}
