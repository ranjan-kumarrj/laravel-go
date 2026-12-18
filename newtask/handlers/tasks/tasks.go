package tasks

import (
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

type IndexPage struct { Tasks []models.Task }
type TaskPage struct { Task models.Task }


func Index(r *web.Request) *web.Response {
	tasks, err := model.Query[models.Task]().OrderByDesc("id").Get(r)
	if err != nil { return web.Fail(err) }
	return web.View("tasks.index", IndexPage{Tasks: tasks})
}

func Create(*web.Request) *web.Response { return web.View("tasks.create", nil) }

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TaskForm]()
	if err != nil { return web.Fail(err) }
	task := models.Task{Title: form.Title}
	if err := model.Create(r, &task); err != nil { return web.Fail(err) }
	return web.Redirect("/tasks")
}

func Show(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil { return web.Fail(err) }
	return web.View("tasks.show", TaskPage{Task: task})
}

func Edit(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil { return web.Fail(err) }
	return web.View("tasks.edit", TaskPage{Task: task})
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil { return web.Fail(err) }
	form, err := r.Validate[TaskForm]()
	if err != nil { return web.Fail(err) }
	task.Title, task.Done = form.Title, form.Done
	if err := model.Save(r, &task); err != nil { return web.Fail(err) }
	return web.Redirect("/tasks")
}

func Toggle(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil { return web.Fail(err) }
	task.Done = !task.Done
	if err := model.Save(r, &task); err != nil { return web.Fail(err) }
	return web.Redirect("/tasks")
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil { return web.Fail(err) }
	if err := model.Delete(r, &task); err != nil { return web.Fail(err) }
	return web.Redirect("/tasks")
}
