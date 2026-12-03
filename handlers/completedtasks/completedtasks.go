package completedtasks

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	if _, err := model.Query[models.Task]().
		Scope(models.Active).
		Scope(models.Completed).
		Update(r, db.Values{"deleted_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tasks.index")
}
