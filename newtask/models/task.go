package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Task struct {
	model.Model

	ID             int64      `json:"id"`
	UserID         int64      `json:"user_id"`
	Title          string     `json:"title"`
	Done           bool       `json:"done" db:",default"`
	ApprovalStatus string     `json:"approval_status" db:",default"`
	ApprovedBy     *int64     `json:"approved_by"`
	CreatedAt      *time.Time `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at"`
}

func UpdateTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin() || user.ID == task.UserID)
	}
}

func DeleteTask(task *Task) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin() || user.ID == task.UserID)
	}
}

func ApproveTask() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin())
	}
}
