package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"todo-api-laravel-go/database/factories"
	"todo-api-laravel-go/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
	{Name: "todos", Run: todos},
}

func todos(ctx context.Context) error {
	count, err := model.Query[models.Todo]().Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	items := []models.Todo{
		{Title: "Update README badges", Priority: models.PriorityLow, Done: true},
		{Title: "Review pull requests", Priority: models.PriorityNormal, Done: false},
		{Title: "Deploy release v2.0", Priority: models.PriorityHigh, Done: false},
	}

	return model.CreateMany(ctx, items)
}

func database(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})
	if err != nil {
		return err
	}

	return todos(ctx)
}
