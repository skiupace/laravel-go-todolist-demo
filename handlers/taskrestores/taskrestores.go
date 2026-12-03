package taskrestores

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &task, db.Values{
		"deleted_at": nil,
	}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tasks.index")
}
