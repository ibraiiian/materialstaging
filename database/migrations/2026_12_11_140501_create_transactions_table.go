package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("staging_item_id").Nullable().References("staging_items").NullOnDelete()
		table.String("name").Length(255)
		table.String("size").Length(100).Default("")
		table.String("unit").Length(50).Default("")
		table.String("category").Length(100)
		table.Double("qty")
		table.BigInteger("price")
		table.BigInteger("subtotal")
		table.Timestamps()

		table.Index("staging_item_id").Name("idx_transactions_staging_item_id")
		table.Index("created_at").Name("idx_transactions_created_at")
	})
}
