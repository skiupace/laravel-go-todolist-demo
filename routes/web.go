package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/completedtasks"
	"app/handlers/taskbatchrestores"
	"app/handlers/taskrestores"
	"app/handlers/tasks"
)

func Web(r *routing.Router, cfg *config.Config) {
	r.Get("/", tasks.Index).Name("tasks.index")
	r.Post("/tasks", tasks.Store).Name("tasks.store")
	r.Patch("/tasks/{task}", tasks.Update).Name("tasks.update")
	r.Delete("/tasks/completed", completedtasks.Destroy).Name("tasks.completed.destroy")
	r.Delete("/tasks/{task}", tasks.Destroy).Name("tasks.destroy")
	r.Post("/tasks/{task}/restore", taskrestores.Store).Name("tasks.restore")
	r.Post("/tasks/restore-batch", taskbatchrestores.Store).Name("tasks.restore-batch")

	r.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
