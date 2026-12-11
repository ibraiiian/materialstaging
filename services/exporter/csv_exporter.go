package exporter

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/revenue"
)

const (
	ModePending = "pending"
	ModeAll     = "all"
)

var (
	utf8BOM = []byte{0xEF, 0xBB, 0xBF}
	headers = []string{"name", "size", "unit", "category", "latest_price", "updated_at"}

	ErrNoPendingItems = errors.New("tidak ada item staging berstatus pending untuk diekspor")
	ErrNoItems        = errors.New("belum ada data staging untuk diekspor")
	ErrInvalidMode    = errors.New("mode ekspor tidak valid")
)

type ExportResult struct {
	Filename      string
	Content       []byte
	ExportedCount int
}

// BuildCSV encodes staging items into UTF-8 BOM RFC 4180 CSV bytes with WIB timestamps.
func BuildCSV(items []models.StagingItem) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write(utf8BOM)

	w := csv.NewWriter(&buf)
	if err := w.Write(headers); err != nil {
		return nil, err
	}

	wib := revenue.WIB()
	for _, item := range items {
		row := []string{
			item.Name,
			item.Size,
			item.Unit,
			item.Category,
			strconv.FormatInt(item.LatestPrice, 10),
			item.UpdatedAt.In(wib).Format("2006-01-02 15:04:05"),
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// ExportCSV exports staging items in either "pending" (marks exported rows synced) or "all" mode.
func ExportCSV(ctx context.Context, mode string) (ExportResult, error) {
	if mode == "" {
		mode = ModePending
	}
	if mode != ModePending && mode != ModeAll {
		return ExportResult{}, ErrInvalidMode
	}

	nowUTC := date.Now(ctx).UTC()
	filename := fmt.Sprintf("staging-toko-bangunan-%s.csv", nowUTC.In(revenue.WIB()).Format("20060102-150405"))

	return db.TransactionValue(ctx, func(ctx context.Context) (ExportResult, error) {
		query := model.Query[models.StagingItem]()
		if mode == ModePending {
			query = query.WhereEq("sync_status", models.SyncStatusPending)
		}

		items, err := query.
			OrderBy("category").
			OrderBy("name").
			OrderBy("size").
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return ExportResult{}, err
		}

		if len(items) == 0 {
			if mode == ModePending {
				return ExportResult{}, ErrNoPendingItems
			}
			return ExportResult{}, ErrNoItems
		}

		content, err := BuildCSV(items)
		if err != nil {
			return ExportResult{}, err
		}

		if mode == ModePending {
			if _, err := db.Table("staging_items").
				WhereIn("id", model.Keys(items)).
				Update(ctx, db.Values{
					"sync_status":      models.SyncStatusSynced,
					"last_exported_at": nowUTC,
					"updated_at":       nowUTC,
				}); err != nil {
				return ExportResult{}, err
			}
		}

		return ExportResult{
			Filename:      filename,
			Content:       content,
			ExportedCount: len(items),
		}, nil
	})
}
