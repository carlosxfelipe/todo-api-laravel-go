package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTodosTable(ctx context.Context) error {
	return schema.Create(ctx, "todos", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Enum("priority", "low", "normal", "high").Default("normal")
		table.Boolean("done").Default(false)
		table.Timestamps()
	})
}
