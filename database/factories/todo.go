package factories

import (
	"go.laravel.com/factory"

	"todo-api-laravel-go/models"
)

var Todo = factory.New(func(fake *factory.Faker) models.Todo {
	return models.Todo{
		Title:    fake.Sentence(),
		Priority: models.PriorityNormal,
		Done:     false,
	}
})

func TodoPriority(priority models.Priority) func(*factory.Faker, *models.Todo) {
	return func(_ *factory.Faker, todo *models.Todo) {
		todo.Priority = priority
	}
}

func TodoDone(_ *factory.Faker, todo *models.Todo) {
	todo.Done = true
}
