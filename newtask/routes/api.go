package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/tasks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/tasks", tasks.APIIndex)
	route.Get("/tasks/{task}", tasks.APIShow)
	route.Post("/tasks", tasks.APIStore)
	route.Put("/tasks/{task}", tasks.APIUpdate)
	route.Delete("/tasks/{task}", tasks.APIDestroy)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
