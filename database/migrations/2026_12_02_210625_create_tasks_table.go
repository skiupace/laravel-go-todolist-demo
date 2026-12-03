package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Enum("state", "pending", "in_progress", "done").Default("pending")
		table.SoftDeletes()
		table.Timestamps()
	})
}
