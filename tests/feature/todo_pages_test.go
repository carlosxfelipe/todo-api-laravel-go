package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"todo-api-laravel-go/database/factories"
	"todo-api-laravel-go/models"
	"todo-api-laravel-go/tests"
)

func TestTodosPageRendersExistingTodos(t *testing.T) {
	client := tests.New(t)

	first := client.Create(factories.Todo.State(factories.TodoPriority(models.PriorityHigh)))
	second := client.Create(factories.Todo.State(factories.TodoDone))

	client.Get("/").
		AssertOK().
		AssertInertia("Todos/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("todos", 2).
				First("todos", func(todo *webtest.JSON) {
					todo.Equals("id", second.ID).
						Equals("title", second.Title).
						Equals("done", true).
						Etc()
				}).
				Contains("todos", map[string]any{
					"id":         first.ID,
					"title":      first.Title,
					"priority":   "high",
					"done":       false,
					"created_at": first.CreatedAt,
					"updated_at": first.UpdatedAt,
				})
		})
}

func TestTodosCanBeManagedThroughInertiaRoutes(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().
		PostJSON("/todos", map[string]any{"title": "Build shadcn UI", "priority": "high"}).
		AssertFound()

	client.AssertDatabaseHas("todos", db.Values{
		"title":    "Build shadcn UI",
		"priority": "high",
		"done":     false,
	})

	todo, err := model.Query[models.Todo]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.WithHeader("X-Inertia", "true").
		WithoutRedirects().
		PatchJSON(fmt.Sprintf("/todos/%d", todo.ID), map[string]any{"done": true, "title": "Ship shadcn UI"}).
		AssertStatus(303)

	client.AssertDatabaseHas("todos", db.Values{
		"id":    todo.ID,
		"title": "Ship shadcn UI",
		"done":  true,
	})

	client.WithHeader("X-Inertia", "true").
		WithoutRedirects().
		DeleteJSON(fmt.Sprintf("/todos/%d", todo.ID)).
		AssertStatus(303)

	client.AssertModelMissing(&todo)
}
