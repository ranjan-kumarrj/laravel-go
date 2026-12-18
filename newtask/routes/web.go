package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/tasks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", tasks.Index).Name(task.index)
	route.Get("/tasks", tasks.Index)
	route.Get("/tasks/create", tasks.Create)
	route.Post("/tasks", tasks.Store)
	route.Get("/tasks/{task}", tasks.Show)
	route.Get("/tasks/{task}/edit", tasks.Edit)
	route.Post("/tasks/{task}/update", tasks.Update)
	route.Post("/tasks/{task}/toggle", tasks.Toggle)
	route.Post("/tasks/{task}/delete", tasks.Destroy)
}
