package tasks

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func APIIndex(r *web.Request) *web.Response {
	tasks, err := model.Query[models.Task]().OrderByDesc("id").Get(r)
	if err != nil { return web.Fail(err) }
	return web.JSON(tasks)
}

func APIShow(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil { return web.Fail(err) }
	return web.JSON(task)
}

func APIStore(r *web.Request) *web.Response {
	form, err := r.Validate[TaskForm]()
	if err != nil { return web.Fail(err) }
	task := models.Task{Title: form.Title, Done: form.Done}
	if err := model.Create(r, &task); err != nil { return web.Fail(err) }
	return web.JSON(task).WithStatus(http.StatusCreated)
}

func APIUpdate(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil { return web.Fail(err) }
	form, err := r.Validate[TaskForm]()
	if err != nil { return web.Fail(err) }
	task.Title, task.Done = form.Title, form.Done
	if err := model.Save(r, &task); err != nil { return web.Fail(err) }
	return web.JSON(task)
}

func APIDestroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil { return web.Fail(err) }
	if err := model.Delete(r, &task); err != nil { return web.Fail(err) }
	return web.Text("").WithStatus(http.StatusNoContent)
}
