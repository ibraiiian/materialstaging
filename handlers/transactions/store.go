package transactions

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services/cashier"
)

// Store creates a transaction and atomically upserts its deduplicated staging item.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TransactionForm]()
	if err != nil {
		return web.Fail(err)
	}

	tx, err := cashier.CreateTransaction(r, form.toInput())
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Transaksi %s berhasil dicatat.", tx.Name))
	return web.RedirectRoute("cashier.index")
}
