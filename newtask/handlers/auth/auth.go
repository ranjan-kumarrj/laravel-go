package auth

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type RegisterForm struct {
	Name     string `json:"name" form:"name"`
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
	Role     string `json:"role" form:"role"`
}

func (f *RegisterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), rule.Unique("users", "email")),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
		rule.Field(&f.Role, rule.In("user", "admin")),
	)
}

type LoginForm struct {
	Email    string `json:"email" form:"email"`
	Password string `json:"password" form:"password"`
	Remember bool   `json:"remember" form:"remember"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func ShowRegister(*web.Request) *web.Response {
	return web.View("auth.register", nil)
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashedPassword, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	role := form.Role
	if role == "" {
		role = "user"
	}

	user := models.User{
		Name:     form.Name,
		Email:    form.Email,
		Password: hashedPassword,
		Role:     role,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/tasks")
}

func ShowLogin(*web.Request) *web.Response {
	return web.View("auth.login", nil)
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.AttemptThrottled(r, form.Email, form.Password, form.Remember, rate.PerMinute(5)); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/tasks")
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/login")
}
