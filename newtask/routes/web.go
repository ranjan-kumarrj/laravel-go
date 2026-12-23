package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	authhandler "app/handlers/auth"
	"app/handlers/tasks"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Group(func(r *routing.Router) {
		r.Middleware(middleware.GuestOnly{})
		r.Get("/login", authhandler.ShowLogin).Name("login")
		r.Post("/login", authhandler.Login)
		r.Get("/register", authhandler.ShowRegister).Name("register")
		r.Post("/register", authhandler.Register)
	})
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

		r.Group(func(admin *routing.Router) {
			admin.Middleware(middleware.RequireRole{Roles: []string{"admin"}})
			admin.Post("/tasks/{task}/approve", tasks.Approve)
			admin.Post("/tasks/{task}/reject", tasks.Reject)
		})
	})
}
