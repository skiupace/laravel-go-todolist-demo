package models

import (
	"time"

	"go.laravel.com/model"
)

type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusDone       TaskStatus = "done"
)

type Task struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	State     TaskStatus `json:"state" db:",default"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func Active(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNull("deleted_at")
}

func Trashed(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNotNull("deleted_at")
}

func Completed(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereEq("state", TaskStatusDone)
}
