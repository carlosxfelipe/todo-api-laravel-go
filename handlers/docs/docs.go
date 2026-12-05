package docs

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/web"

	"todo-api-laravel-go/support/scalar"
)

func Handler() http.HandlerFunc {
	return scalar.Handler(scalar.Config{
		Title:   "Todo API",
		SpecURL: "/api/v1/openapi.json",
		Theme:   scalar.ThemeFastify,
		Layout:  "classic",
	})
}

func OpenAPI(*web.Request) *web.Response {
	return web.JSON(openAPISpec()).WithHeader("X-Content-Type-Options", "nosniff")
}

func openAPISpec() map[string]any {
	todoIDParam := map[string]any{
		"name":        "todo",
		"in":          "path",
		"required":    true,
		"description": "Todo identifier",
		"schema":      map[string]any{"type": "integer", "format": "int64", "minimum": 1},
		"example":     1,
	}

	notFoundResponse := map[string]any{
		"description": "Todo not found",
		"content": map[string]any{
			"application/json": map[string]any{
				"schema": map[string]any{"$ref": "#/components/schemas/ErrorResponse"},
			},
		},
	}

	validationErrorResponse := map[string]any{
		"description": "Validation failed",
		"content": map[string]any{
			"application/json": map[string]any{
				"schema": map[string]any{"$ref": "#/components/schemas/ValidationErrorResponse"},
			},
		},
	}

	todoOKResponse := func(description string) map[string]any {
		return map[string]any{
			"description": description,
			"content": map[string]any{
				"application/json": map[string]any{
					"schema": map[string]any{"$ref": "#/components/schemas/Todo"},
				},
			},
		}
	}

	return map[string]any{
		"openapi": "3.1.0",
		"info": map[string]any{
			"title":       "Todo API",
			"version":     "1.0.0",
			"description": "Simple API for managing todo items.",
		},
		"servers": []map[string]any{
			{
				"url":         "/api/v1",
				"description": "API v1",
			},
		},
		"paths": map[string]any{
			"/todos": map[string]any{
				"get": map[string]any{
					"summary":     "List all todos",
					"description": "Returns all todo items in the database, with optional filtering by completion status and priority.",
					"operationId": "listTodos",
					"tags":        []string{"Todos"},
					"parameters": []map[string]any{
						{
							"name":        "done",
							"in":          "query",
							"required":    false,
							"description": "Filter by completion status",
							"schema":      map[string]any{"type": "boolean"},
						},
						{
							"name":        "priority",
							"in":          "query",
							"required":    false,
							"description": "Filter by task priority",
							"schema":      map[string]any{"type": "string", "enum": []string{"low", "normal", "high"}},
						},
					},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "List of todos",
							"content": map[string]any{
								"application/json": map[string]any{
									"schema": map[string]any{
										"type":  "array",
										"items": map[string]any{"$ref": "#/components/schemas/Todo"},
									},
								},
							},
						},
					},
				},
				"post": map[string]any{
					"summary":     "Create a new todo",
					"description": "Validates the input payload and creates a new todo item.",
					"operationId": "createTodo",
					"tags":        []string{"Todos"},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{"$ref": "#/components/schemas/StoreTodo"},
							},
						},
					},
					"responses": map[string]any{
						"201": todoOKResponse("Todo created"),
						"422": validationErrorResponse,
					},
				},
			},
			"/todos/{todo}": map[string]any{
				"get": map[string]any{
					"summary":     "Get todo by ID",
					"description": "Retrieves a single todo item by its unique identifier.",
					"operationId": "showTodo",
					"tags":        []string{"Todos"},
					"parameters":  []map[string]any{todoIDParam},
					"responses": map[string]any{
						"200": todoOKResponse("Todo found"),
						"404": notFoundResponse,
					},
				},
				"put": map[string]any{
					"summary":     "Replace a todo",
					"description": "Validates the full payload and replaces an existing todo item.",
					"operationId": "updateTodo",
					"tags":        []string{"Todos"},
					"parameters":  []map[string]any{todoIDParam},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{"$ref": "#/components/schemas/UpdateTodo"},
							},
						},
					},
					"responses": map[string]any{
						"200": todoOKResponse("Todo updated"),
						"404": notFoundResponse,
						"422": validationErrorResponse,
					},
				},
				"patch": map[string]any{
					"summary":     "Partially update a todo",
					"description": "Updates only the provided fields of an existing todo item.",
					"operationId": "patchTodo",
					"tags":        []string{"Todos"},
					"parameters":  []map[string]any{todoIDParam},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{"$ref": "#/components/schemas/PatchTodo"},
							},
						},
					},
					"responses": map[string]any{
						"200": todoOKResponse("Todo updated"),
						"404": notFoundResponse,
						"422": validationErrorResponse,
					},
				},
				"delete": map[string]any{
					"summary":     "Delete a todo",
					"description": "Deletes an existing todo item by its unique identifier.",
					"operationId": "destroyTodo",
					"tags":        []string{"Todos"},
					"parameters":  []map[string]any{todoIDParam},
					"responses": map[string]any{
						"204": map[string]any{"description": "Todo deleted"},
						"404": notFoundResponse,
					},
				},
			},
			"/version": map[string]any{
				"get": map[string]any{
					"summary":     "Framework version",
					"description": "Returns the installed Laravel for Go framework version.",
					"operationId": "apiVersion",
					"tags":        []string{"System"},
					"responses": map[string]any{
						"200": map[string]any{
							"description": "Framework version payload",
							"content": map[string]any{
								"application/json": map[string]any{
									"schema": map[string]any{
										"type":     "object",
										"required": []string{"laravel"},
										"properties": map[string]any{
											"laravel": map[string]any{"type": "string", "example": laravel.Version},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"components": map[string]any{
			"schemas": map[string]any{
				"Priority": map[string]any{
					"type": "string",
					"enum": []string{"low", "normal", "high"},
				},
				"Todo": map[string]any{
					"type":     "object",
					"required": []string{"id", "title", "priority", "done", "created_at", "updated_at"},
					"properties": map[string]any{
						"id":         map[string]any{"type": "integer", "format": "int64", "example": 1},
						"title":      map[string]any{"type": "string", "example": "Review pull requests"},
						"priority":   map[string]any{"$ref": "#/components/schemas/Priority"},
						"done":       map[string]any{"type": "boolean", "example": false},
						"created_at": map[string]any{"type": "string", "format": "date-time"},
						"updated_at": map[string]any{"type": "string", "format": "date-time"},
					},
				},
				"StoreTodo": map[string]any{
					"type":     "object",
					"required": []string{"title"},
					"properties": map[string]any{
						"title": map[string]any{
							"type":      "string",
							"minLength": 3,
							"maxLength": 255,
							"example":   "Review pull requests",
						},
						"priority": map[string]any{
							"$ref":    "#/components/schemas/Priority",
							"default": "normal",
							"example": "normal",
						},
					},
				},
				"UpdateTodo": map[string]any{
					"type":     "object",
					"required": []string{"title", "priority", "done"},
					"properties": map[string]any{
						"title": map[string]any{
							"type":      "string",
							"minLength": 3,
							"maxLength": 255,
							"example":   "Review pull requests",
						},
						"priority": map[string]any{"$ref": "#/components/schemas/Priority"},
						"done":     map[string]any{"type": "boolean", "example": true},
					},
				},
				"PatchTodo": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title": map[string]any{
							"type":      "string",
							"minLength": 3,
							"maxLength": 255,
							"example":   "Deploy release v2.1",
						},
						"priority": map[string]any{"$ref": "#/components/schemas/Priority"},
						"done":     map[string]any{"type": "boolean", "example": true},
					},
				},
				"ErrorResponse": map[string]any{
					"type":     "object",
					"required": []string{"message"},
					"properties": map[string]any{
						"message": map[string]any{"type": "string"},
					},
				},
				"ValidationErrorResponse": map[string]any{
					"type":     "object",
					"required": []string{"message", "errors"},
					"properties": map[string]any{
						"message": map[string]any{"type": "string"},
						"errors": map[string]any{
							"type": "object",
							"additionalProperties": map[string]any{
								"type":  "array",
								"items": map[string]any{"type": "string"},
							},
						},
					},
				},
			},
		},
	}
}
