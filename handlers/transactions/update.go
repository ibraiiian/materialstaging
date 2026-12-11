package transactions

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services/cashier"
)

// Update edits an existing transaction and resynchronizes affected staging prices.
func Update(r *web.Request) *web.Response {
	tx, err := model.FromRoute[models.Transaction](r, "transaction")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TransactionForm]()
	if err != nil {
		return web.Fail(err)
	}

	updated, err := cashier.UpdateTransaction(r, &tx, form.toInput())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Transaksi %s berhasil diperbarui.", updated.Name))
	return web.Back()
}
