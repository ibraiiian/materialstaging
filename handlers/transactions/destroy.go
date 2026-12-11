package transactions

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/cashier"
)

// Destroy voids a transaction and resynchronizes the staging item's latest_price.
func Destroy(r *web.Request) *web.Response {
	tx, err := model.FromRoute[models.Transaction](r, "transaction")
	if err != nil {
		return web.Fail(err)
	}

	name := tx.Name
	if err := cashier.DeleteTransaction(r, &tx); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Transaksi %s berhasil dihapus.", name))
	return web.Back()
}
