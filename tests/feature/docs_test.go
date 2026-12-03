package feature_test

import (
	"testing"

	"todo-api-laravel-go/support/scalar"
	"todo-api-laravel-go/tests"
)

func TestDocsRedirectsToV1Docs(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/docs").AssertRedirect("/api/v1/docs")
}

func TestDocsRendersScalarUIWithSecurityHeaders(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/v1/docs").
		AssertOK().
		AssertHeaderContains("content-type", "text/html").
		AssertHeader("x-content-type-options", "nosniff").
		AssertHeader("x-frame-options", "DENY").
		AssertHeader("referrer-policy", "no-referrer").
		AssertHeaderContains("content-security-policy", "cdn.jsdelivr.net").
		AssertSeeHTML("<title>Todo API</title>").
		AssertSeeHTML(`data-url="/api/v1/openapi.json"`).
		AssertSeeHTML(`src="` + scalar.DefaultCDN + `"`).
		AssertSeeHTML(`integrity="` + scalar.DefaultSRI + `"`).
		AssertSeeHTML("&#34;theme&#34;:&#34;fastify&#34;").
		AssertSeeHTML("&#34;layout&#34;:&#34;classic&#34;")
}

func TestOpenAPISpecDocumentsTodoRoutes(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/v1/openapi.json").
		AssertOK().
		AssertHeaderContains("content-type", "application/json").
		AssertHeader("x-content-type-options", "nosniff").
		AssertJSON(map[string]any{
			"openapi": "3.1.0",
			"info": map[string]any{
				"title":   "Todo API",
				"version": "1.0.0",
			},
			"servers": []any{
				map[string]any{
					"url":         "/api/v1",
					"description": "API v1",
				},
			},
			"paths": map[string]any{
				"/todos": map[string]any{
					"get":  map[string]any{"operationId": "listTodos"},
					"post": map[string]any{"operationId": "createTodo"},
				},
				"/todos/{todo}": map[string]any{
					"get":    map[string]any{"operationId": "showTodo"},
					"put":    map[string]any{"operationId": "updateTodo"},
					"patch":  map[string]any{"operationId": "patchTodo"},
					"delete": map[string]any{"operationId": "destroyTodo"},
				},
				"/version": map[string]any{
					"get": map[string]any{"operationId": "apiVersion"},
				},
			},
		})
}
