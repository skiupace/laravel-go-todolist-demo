package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Task = factory.New(func(fake *factory.Faker) models.Task {
	return models.Task{
		Title: fake.Sentence(),
		State: models.TaskStatusPending,
	}
})

func Pending(_ *factory.Faker, task *models.Task) {
	task.State = models.TaskStatusPending
}

func InProgress(_ *factory.Faker, task *models.Task) {
	task.State = models.TaskStatusInProgress
}

func Done(_ *factory.Faker, task *models.Task) {
	task.State = models.TaskStatusDone
}

func Deleted(fake *factory.Faker, task *models.Task) {
	task.DeletedAt = new(fake.Past(time.Hour))
}

func Titled(title string) func(*factory.Faker, *models.Task) {
	return func(_ *factory.Faker, task *models.Task) {
		task.Title = title
	}
}
