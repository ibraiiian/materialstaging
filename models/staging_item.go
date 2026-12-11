package models

import "time"

const (
	SyncStatusPending = "pending"
	SyncStatusSynced  = "synced"
)

type StagingItem struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	Size           string     `json:"size" db:",default"`
	Unit           string     `json:"unit" db:",default"`
	NormalizedName string     `json:"normalized_name"`
	NormalizedSize string     `json:"normalized_size" db:",default"`
	NormalizedUnit string     `json:"normalized_unit" db:",default"`
	Category       string     `json:"category"`
	LatestPrice    int64      `json:"latest_price"`
	SyncStatus     string     `json:"sync_status" db:",default"`
	LastExportedAt *time.Time `json:"last_exported_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Transactions []Transaction `json:"transactions,omitzero" model:"has_many"`
}
