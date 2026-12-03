package todos

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"todo-api-laravel-go/models"
)

type TodoFilters struct {
	Done     *bool            `json:"done"`
	Priority *models.Priority `json:"priority"`
}

func (f *TodoFilters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Priority, rule.In(models.PriorityLow, models.PriorityNormal, models.PriorityHigh)),
	)
}

type StoreTodo struct {
	Title    string           `json:"title"`
	Priority *models.Priority `json:"priority"`
}

func (f *StoreTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title,
			rule.Required.Message("Title is required."),
			rule.Min(3).Message("Title must be at least 3 characters."),
			rule.Max(255),
		),
		rule.Field(&f.Priority,
			rule.In(models.PriorityLow, models.PriorityNormal, models.PriorityHigh).
				Message("Priority must be low, normal, or high."),
		).Invalid("Priority must be low, normal, or high."),
	)
}

type UpdateTodo struct {
	Title    string          `json:"title"`
	Priority models.Priority `json:"priority"`
	Done     *bool           `json:"done"`
}

func (f *UpdateTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title,
			rule.Required.Message("Title is required."),
			rule.Min(3).Message("Title must be at least 3 characters."),
			rule.Max(255),
		),
		rule.Field(&f.Priority,
			rule.Required.Message("Priority is required."),
			rule.In(models.PriorityLow, models.PriorityNormal, models.PriorityHigh).
				Message("Priority must be low, normal, or high."),
		).Invalid("Priority must be low, normal, or high."),
		rule.Field(&f.Done, rule.Required),
	)
}

type PatchTodo struct {
	Title    validation.Sometimes[string]          `json:"title"`
	Priority validation.Sometimes[models.Priority] `json:"priority"`
	Done     validation.Sometimes[bool]            `json:"done"`
}

func (f *PatchTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title,
			rule.Required,
			rule.Min(3).Message("Title must be at least 3 characters."),
			rule.Max(255),
		),
		rule.Field(&f.Priority,
			rule.Required,
			rule.In(models.PriorityLow, models.PriorityNormal, models.PriorityHigh).
				Message("Priority must be low, normal, or high."),
		).Invalid("Priority must be low, normal, or high."),
		rule.Field(&f.Done, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	var filters TodoFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	todos, err := model.Query[models.Todo]().
		When(filters.Done != nil, func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
			return q.WhereEq("done", *filters.Done)
		}).
		When(filters.Priority != nil, func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
			return q.WhereEq("priority", *filters.Priority)
		}).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(todos)
}

func Show(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(todo)
}

func Store(r *web.Request) *web.Response {
	var form StoreTodo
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

	return web.Created(todo)
}

func Update(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	var form UpdateTodo
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &todo, db.Values{
		"title":    form.Title,
		"priority": form.Priority,
		"done":     *form.Done,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(todo)
}

func Patch(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	var form PatchTodo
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

	return web.JSON(todo)
}

func Destroy(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
