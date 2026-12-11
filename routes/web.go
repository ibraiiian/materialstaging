package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/transactions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", transactions.Index).Name("cashier.index")
	route.Post("/transactions", transactions.Store).Name("transactions.store")
	route.Put("/transactions/{transaction}", transactions.Update).Name("transactions.update")
	route.Delete("/transactions/{transaction}", transactions.Destroy).Name("transactions.destroy")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
