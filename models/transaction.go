package models

import "time"

type Transaction struct {
	ID            int64     `json:"id"`
	StagingItemID *int64    `json:"staging_item_id"`
	Name          string    `json:"name"`
	Size          string    `json:"size" db:",default"`
	Unit          string    `json:"unit" db:",default"`
	Category      string    `json:"category"`
	Qty           float64   `json:"qty"`
	Price         int64     `json:"price"`
	Subtotal      int64     `json:"subtotal"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	StagingItem *StagingItem `json:"staging_item,omitzero" model:"belongs_to"`
}
