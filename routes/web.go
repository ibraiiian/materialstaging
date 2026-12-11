package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/staging"
	"app/handlers/transactions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", transactions.Index).Name("cashier.index")
	route.Post("/transactions", transactions.Store).Name("transactions.store")
	route.Put("/transactions/{transaction}", transactions.Update).Name("transactions.update")
	route.Delete("/transactions/{transaction}", transactions.Destroy).Name("transactions.destroy")

	route.Get("/staging", staging.Index).Name("staging.index")
	route.Put("/staging/{item}", staging.Update).Name("staging.update")
	route.Delete("/staging/{item}", staging.Destroy).Name("staging.destroy")
	route.Post("/staging/{item}/reset-status", staging.ResetStatus).Name("staging.reset-status")
	route.Post("/staging/export", staging.Export).Name("staging.export")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
