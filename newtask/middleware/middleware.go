package middleware

import (
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/web"

	"app/models"
)

// RequestLogger is a global middleware that attaches a request ID and logs each request.
type RequestLogger struct{}

func (RequestLogger) Handle(r *web.Request, next web.Next) *web.Response {
	start := time.Now()
	reqID := uuid.NewString()

	res := next(r)
	if res != nil {
		res.Header("X-Request-ID", reqID)
	}

	slog.Info("http request",
		"request_id", reqID,
		"method", r.Method(),
		"path", r.Path(),
		"duration_ms", time.Since(start).Milliseconds(),
	)
	return res
}

// RequireRole is a group-based middleware that restricts access to users with one of the given roles.
type RequireRole struct {
	Roles []string
}

func (m RequireRole) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !slices.Contains(m.Roles, user.Role) {
		return web.Text("Forbidden").WithStatus(http.StatusForbidden)
	}
	return next(r)
}

// GuestOnly is a route/group middleware that redirects signed-in users to /tasks.
type GuestOnly struct{}

func (GuestOnly) Handle(r *web.Request, next web.Next) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.Redirect("/tasks")
	}
	return next(r)
}
