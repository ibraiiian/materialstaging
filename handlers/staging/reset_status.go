package staging

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	stagingSvc "app/services/staging"
)

// ResetStatus marks a synced staging item back to pending for the next CSV export.
func ResetStatus(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.StagingItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	if err := stagingSvc.ResetToPending(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Status %s dikembalikan ke pending.", item.Name))
	return web.Back()
}
