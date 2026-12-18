package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Boolean("done").Default(false)
		table.DateTime("created_at").Precision(6).Nullable()
		table.DateTime("updated_at").Precision(6).Nullable()
	})
}



