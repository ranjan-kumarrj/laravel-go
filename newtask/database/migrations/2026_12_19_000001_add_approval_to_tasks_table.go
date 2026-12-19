package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addApprovalToTasksTable(ctx context.Context) error {
	return schema.Alter(ctx, "tasks", func(table *schema.Blueprint) {
		table.BigInteger("user_id").Default(0)
		table.String("approval_status").Default("pending")
		table.BigInteger("approved_by").Nullable()
	})
}
