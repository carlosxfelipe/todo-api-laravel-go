package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"todo-api-laravel-go/handlers/todos"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/todos", todos.Index)
	route.Post("/todos", todos.Store)
	route.Get("/todos/{todo}", todos.Show)
	route.Put("/todos/{todo}", todos.Update)
	route.Patch("/todos/{todo}", todos.Patch)
	route.Delete("/todos/{todo}", todos.Destroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
