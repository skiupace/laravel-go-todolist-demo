package taskbatchrestores

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type RestoreBatch struct {
	IDs []int64 `json:"ids"`
}

func (f *RestoreBatch) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required, rule.Min(1), rule.Each(rule.Min(1))),
	)
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[RestoreBatch]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.Task]().
		Scope(models.Trashed).
		WhereIn("id", input.IDs).
		Update(r, db.Values{"deleted_at": nil}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("tasks.index")
}
