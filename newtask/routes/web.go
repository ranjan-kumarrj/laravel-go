package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	authhandler "app/handlers/auth"
	"app/handlers/tasks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", authhandler.ShowLogin).Name("login")
	route.Post("/login", authhandler.Login)
	route.Get("/register", authhandler.ShowRegister).Name("register")
	route.Post("/register", authhandler.Register)
	route.Post("/logout", authhandler.Logout).Name("logout")

	route.Group(func(r *routing.Router) {
		r.Middleware(auth.Authenticate{})

		r.Get("/", tasks.Index).Name("task.index")
		r.Get("/tasks", tasks.Index)
		r.Get("/tasks/create", tasks.Create)
		r.Post("/tasks", tasks.Store)
		r.Get("/tasks/{task}", tasks.Show)
		r.Get("/tasks/{task}/edit", tasks.Edit)
		r.Post("/tasks/{task}/update", tasks.Update)
		r.Post("/tasks/{task}/toggle", tasks.Toggle)
		r.Post("/tasks/{task}/delete", tasks.Destroy)
		r.Post("/tasks/{task}/approve", tasks.Approve)
		r.Post("/tasks/{task}/reject", tasks.Reject)
	})
}
