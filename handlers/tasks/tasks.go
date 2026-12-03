package tasks

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreTask struct {
	Title string                                  `json:"title"`
	State validation.Sometimes[models.TaskStatus] `json:"state"`
}

func (f *StoreTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.State, rule.Required, rule.In(
			models.TaskStatusPending,
			models.TaskStatusInProgress,
			models.TaskStatusDone,
		)),
	)
}

type UpdateTask struct {
	Title validation.Sometimes[string]            `json:"title"`
	State validation.Sometimes[models.TaskStatus] `json:"state"`
}

func (f *UpdateTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.State, rule.Required, rule.In(
			models.TaskStatusPending,
			models.TaskStatusInProgress,
			models.TaskStatusDone,
		)),
	)
}

func Index(r *web.Request) *web.Response {
	tasks, err := model.Query[models.Task]().
		Scope(models.Active).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tasks/Index", inertia.Props{
		"tasks": tasks,
	})
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[StoreTask]()
	if err != nil {
		return web.Fail(err)
	}

	state := models.TaskStatusPending
	if input.State.Present {
		state = input.State.Value
	}

	task := models.Task{
		Title: input.Title,
		State: state,
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tasks.index")
}

func Update(r *web.Request) *web.Response {
	task, err := model.Query[models.Task]().
		Scope(models.Active).
		FromRoute(r, "task")
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[UpdateTask]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{
		"title": input.Title,
		"state": input.State,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tasks.index")
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.Query[models.Task]().
		Scope(models.Active).
		FromRoute(r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{
		"deleted_at": date.Now(r),
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tasks.index")
}
