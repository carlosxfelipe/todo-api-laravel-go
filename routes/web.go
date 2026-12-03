package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"todo-api-laravel-go/handlers/todopages"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", todopages.Index)
	route.Post("/todos", todopages.Store)
	route.Patch("/todos/{todo}", todopages.Update)
	route.Delete("/todos/{todo}", todopages.Destroy)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
