package staging

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	stagingSvc "app/services/staging"
)

// Destroy deletes a duplicate or erroneous staging item without removing transaction history.
func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.StagingItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	name := item.Name
	if err := stagingSvc.DeleteItem(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Item staging %s berhasil dihapus.", name))
	return web.Back()
}
