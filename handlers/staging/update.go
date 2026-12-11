package staging

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/categorizer"
	stagingSvc "app/services/staging"
)

type UpdateForm struct {
	Name        string `json:"name"`
	Size        string `json:"size"`
	Unit        string `json:"unit"`
	Category    string `json:"category"`
	LatestPrice int64  `json:"latest_price"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), rule.Func(func(ctx context.Context, field validation.Field) error {
			if strings.TrimSpace(field.String()) == "" {
				return field.Fail("Nama barang wajib diisi.")
			}
			return nil
		})),
		rule.Field(&f.Size, rule.Max(100)),
		rule.Field(&f.Unit, rule.Max(50)),
		rule.Field(&f.Category, rule.In(categorizer.Categories...)),
		rule.Field(&f.LatestPrice, rule.Required, rule.Min(1)),
	)
}

// Update edits a staging master item while enforcing normalized uniqueness.
func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.StagingItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}

	updated, err := stagingSvc.UpdateItem(r, &item, stagingSvc.UpdateInput{
		Name:        form.Name,
		Size:        form.Size,
		Unit:        form.Unit,
		Category:    form.Category,
		LatestPrice: form.LatestPrice,
	})
	if err != nil {
		if errors.Is(err, stagingSvc.ErrDuplicateStagingItem) {
			var invalid validation.Errors
			invalid.Add("name", err.Error())
			return web.InvalidErrors(invalid)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Data staging %s berhasil diperbarui.", updated.Name))
	return web.Back()
}
