package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"todo-api-laravel-go/database/factories"
	"todo-api-laravel-go/models"
	"todo-api-laravel-go/tests"
)

func TestTodosCanBeListedAndFiltered(t *testing.T) {
	client := tests.New(t)

	lowDone := client.Create(factories.Todo.State(factories.TodoPriority(models.PriorityLow), factories.TodoDone))
	normalPending := client.Create(factories.Todo)
	highPending := client.Create(factories.Todo.State(factories.TodoPriority(models.PriorityHigh)))

	client.GetJSON("/api/v1/todos").
		AssertOK().
		AssertJSONCount("", 3).
		AssertJSON([]any{
			map[string]any{"id": lowDone.ID, "priority": "low", "done": true},
			map[string]any{"id": normalPending.ID, "priority": "normal", "done": false},
			map[string]any{"id": highPending.ID, "priority": "high", "done": false},
		})

	client.GetJSON("/api/v1/todos?done=true").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSON([]any{
			map[string]any{"id": lowDone.ID, "done": true},
		})

	client.GetJSON("/api/v1/todos?priority=high").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSON([]any{
			map[string]any{"id": highPending.ID, "priority": "high"},
		})

	client.GetJSON("/api/v1/todos?done=false&priority=normal").
		AssertOK().
		AssertJSONCount("", 1).
		AssertJSON([]any{
			map[string]any{"id": normalPending.ID},
		})
}

func TestSingleTodoCanBeShown(t *testing.T) {
	client := tests.New(t)

	todo := client.Create(factories.Todo.State(factories.TodoPriority(models.PriorityHigh)))

	client.GetJSON(fmt.Sprintf("/api/v1/todos/%d", todo.ID)).
		AssertOK().
		AssertJSON(map[string]any{
			"id":       todo.ID,
			"title":    todo.Title,
			"priority": "high",
			"done":     false,
		})

	client.GetJSON("/api/v1/todos/999999").AssertNotFound()
}

func TestTodosCanBeCreatedWithDefaultsAndValidated(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/v1/todos", map[string]any{"title": "Write API tests"}).
		AssertCreated().
		AssertJSON(map[string]any{
			"title":    "Write API tests",
			"priority": "normal",
			"done":     false,
		})

	client.PostJSON("/api/v1/todos", map[string]any{"title": "Ship release", "priority": "high"}).
		AssertCreated().
		AssertJSON(map[string]any{
			"title":    "Ship release",
			"priority": "high",
			"done":     false,
		})

	client.AssertDatabaseHas("todos", db.Values{
		"title":    "Ship release",
		"priority": "high",
		"done":     false,
	})

	client.PostJSON("/api/v1/todos", map[string]any{"title": "ab"}).
		AssertUnprocessable().
		AssertInvalid("title")

	client.PostJSON("/api/v1/todos", map[string]any{"title": "Valid title", "priority": "urgent"}).
		AssertUnprocessable().
		AssertInvalid("priority")
}

func TestTodosCanBeReplacedWithPut(t *testing.T) {
	client := tests.New(t)

	todo := client.Create(factories.Todo)

	client.PutJSON(fmt.Sprintf("/api/v1/todos/%d", todo.ID), map[string]any{
		"title":    "Updated title",
		"priority": "high",
		"done":     true,
	}).
		AssertOK().
		AssertJSON(map[string]any{
			"id":       todo.ID,
			"title":    "Updated title",
			"priority": "high",
			"done":     true,
		})

	client.AssertDatabaseHas("todos", db.Values{
		"id":       todo.ID,
		"title":    "Updated title",
		"priority": "high",
		"done":     true,
	})

	client.PutJSON(fmt.Sprintf("/api/v1/todos/%d", todo.ID), map[string]any{"title": "Only title"}).
		AssertUnprocessable().
		AssertInvalid("priority", "done")

	client.PutJSON("/api/v1/todos/999999", map[string]any{
		"title":    "Updated title",
		"priority": "high",
		"done":     true,
	}).AssertNotFound()
}

func TestTodosCanBePartiallyUpdatedWithPatch(t *testing.T) {
	client := tests.New(t)

	todo := client.Create(factories.Todo.State(factories.TodoPriority(models.PriorityLow)))

	client.PatchJSON(fmt.Sprintf("/api/v1/todos/%d", todo.ID), map[string]any{"done": true}).
		AssertOK().
		AssertJSON(map[string]any{
			"id":       todo.ID,
			"title":    todo.Title,
			"priority": "low",
			"done":     true,
		})

	client.PatchJSON(fmt.Sprintf("/api/v1/todos/%d", todo.ID), map[string]any{
		"title":    "Patched title",
		"priority": "high",
	}).
		AssertOK().
		AssertJSON(map[string]any{
			"id":       todo.ID,
			"title":    "Patched title",
			"priority": "high",
			"done":     true,
		})

	client.PatchJSON(fmt.Sprintf("/api/v1/todos/%d", todo.ID), map[string]any{"title": "no"}).
		AssertUnprocessable().
		AssertInvalid("title")

	client.PatchJSON("/api/v1/todos/999999", map[string]any{"done": true}).AssertNotFound()
}

func TestTodosCanBeDeleted(t *testing.T) {
	client := tests.New(t)

	todo := client.Create(factories.Todo)

	client.DeleteJSON(fmt.Sprintf("/api/v1/todos/%d", todo.ID)).AssertNoContent()

	client.AssertModelMissing(&todo)
	client.DeleteJSON("/api/v1/todos/999999").AssertNotFound()
}
