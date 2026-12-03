package todopages

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"todo-api-laravel-go/handlers/todos"
	"todo-api-laravel-go/models"
)

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.Todo]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Todos/Index", inertia.Props{"todos": items})
}

func Store(r *web.Request) *web.Response {
	var form todos.StoreTodo
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	priority := models.PriorityNormal
	if form.Priority != nil {
		priority = *form.Priority
	}

	todo := models.Todo{
		Title:    form.Title,
		Priority: priority,
	}
	if err := model.Create(r, &todo); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task created.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	var form todos.PatchTodo
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &todo, db.Values{
		"title":    form.Title,
		"priority": form.Priority,
		"done":     form.Done,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task updated.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task deleted.")

	return web.Back()
}
