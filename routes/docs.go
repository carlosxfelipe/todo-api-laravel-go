package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"todo-api-laravel-go/handlers/docs"
)

func Docs(route *routing.Router, cfg *config.Config) {
	route.Redirect("/docs", "/api/v1/docs")
	route.Handle("GET /api/v1/docs", docs.Handler())
	route.Get("/api/v1/openapi.json", docs.OpenAPI)
}
