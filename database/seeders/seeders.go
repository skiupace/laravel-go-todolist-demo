package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
	{Name: "tasks", Run: tasks},
}

func database(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})

	return err
}

func tasks(ctx context.Context) error {
	samples := []models.Task{
		{Title: "Review open pull requests", State: models.TaskStatusDone},
		{Title: "Write feature tests for task workflows", State: models.TaskStatusInProgress},
		{Title: "Polish documentation before publishing", State: models.TaskStatusPending},
	}

	return model.CreateMany(ctx, samples)
}
