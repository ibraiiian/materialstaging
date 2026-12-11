package staging

import (
	"bytes"
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/services/exporter"
)

type ExportForm struct {
	Mode string `json:"mode"`
}

func (f *ExportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Mode, rule.In(exporter.ModePending, exporter.ModeAll)),
	)
}

// Export generates and downloads a UTF-8 BOM CSV file of staging items.
func Export(r *web.Request) *web.Response {
	form, err := r.Validate[ExportForm]()
	if err != nil {
		return web.Fail(err)
	}

	mode := form.Mode
	if mode == "" {
		mode = exporter.ModePending
	}

	res, err := exporter.ExportCSV(r, mode)
	if err != nil {
		if errors.Is(err, exporter.ErrNoPendingItems) || errors.Is(err, exporter.ErrNoItems) {
			inertia.Flash(r, "error", err.Error())
			return web.Back()
		}
		return web.Fail(err)
	}

	return web.Attachment(res.Filename, bytes.NewReader(res.Content)).
		WithHeader("Content-Type", "text/csv; charset=utf-8").
		WithHeader("Cache-Control", "no-store")
}
