package seeders

import (
	"context"
	"strconv"

	laravel "go.laravel.com"

	"app/models"
	"go.laravel.com/model"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	for i := 1; i <= 10; i++ {
		task := models.Task{Title: "Sample task " + strconv.Itoa(i), Done: i%3 == 0}
		if err := model.Create(ctx, &task); err != nil {
			return err
		}
	}
	return nil
}
