package tasks

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type TaskForm struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

func (f *TaskForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(255)))
}

type IndexPage struct {
	User  *models.User
	Tasks []models.Task
}
type TaskPage struct {
	User *models.User
	Task models.Task
}

func Index(r *web.Request) *web.Response {
	tasks, err := model.Query[models.Task]().OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("tasks.index", IndexPage{
		User:  models.CurrentUser(r),
		Tasks: tasks,
	})
}

func Create(*web.Request) *web.Response { return web.View("tasks.create", nil) }

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TaskForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	status := "pending"
	if user != nil && user.IsAdmin() {
		status = "approved"
	}
	var userID int64
	if user != nil {
		userID = user.ID
	}
	task := models.Task{
		UserID:         userID,
		Title:          form.Title,
		ApprovalStatus: status,
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/tasks")
}

func Show(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	return web.View("tasks.show", TaskPage{
		User: models.CurrentUser(r),
		Task: task,
	})
}

func Edit(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}
	return web.View("tasks.edit", TaskPage{
		User: models.CurrentUser(r),
		Task: task,
	})
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TaskForm]()
	if err != nil {
		return web.Fail(err)
	}
	task.Title, task.Done = form.Title, form.Done
	if err := model.Save(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/tasks")
}

func Toggle(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}
	task.Done = !task.Done
	if err := model.Save(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/tasks")
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteTask(&task)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/tasks")
}

func Approve(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ApproveTask()); err != nil {
		return web.Fail(err)
	}
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	task.ApprovalStatus = "approved"
	task.ApprovedBy = &user.ID
	if err := model.Save(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/tasks")
}

func Reject(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ApproveTask()); err != nil {
		return web.Fail(err)
	}
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	task.ApprovalStatus = "rejected"
	task.ApprovedBy = &user.ID
	if err := model.Save(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/tasks")
}
