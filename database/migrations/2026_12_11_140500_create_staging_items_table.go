package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStagingItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "staging_items", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(255)
		table.String("size").Length(100).Default("")
		table.String("unit").Length(50).Default("")
		table.String("normalized_name").Length(255)
		table.String("normalized_size").Length(100).Default("")
		table.String("normalized_unit").Length(50).Default("")
		table.String("category").Length(100)
		table.BigInteger("latest_price")
		table.String("sync_status").Length(20).Default("pending")
		table.Timestamp("last_exported_at").Nullable()
		table.Timestamps()

		table.Unique("normalized_name", "normalized_size", "normalized_unit").Name("idx_staging_unique_item")
		table.Index("sync_status").Name("idx_staging_sync_status")
	})
}
