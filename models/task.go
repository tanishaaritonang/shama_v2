package models

import (
	"errors"

	"github.com/Massad/gin-boilerplate/db"
	"github.com/Massad/gin-boilerplate/forms"
)

// Task struct
type Task struct {
	ID          int64  `db:"id" json:"id"`
	UserID      int64  `db:"user_id" json:"user_id"`
	Title       string `db:"title" json:"title"`
	Description string `db:"description" json:"description"`
	Status      string `db:"status" json:"status"`
	CreatedAt   int64  `db:"created_at" json:"created_at"`
	UpdatedAt   int64  `db:"updated_at" json:"updated_at"`
}

// TaskModel struct
type TaskModel struct{}

// Create - create new task
func (m TaskModel) Create(form forms.TaskForm, userID int64) (Task, error) {
	var task Task

	err := db.GetDB().QueryRow(
		"INSERT INTO task (title, description, status, user_id) VALUES ($1, $2, 'pending', $3) RETURNING id, created_at, updated_at",
		form.Title, form.Description, userID,
	).Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)

	if err != nil {
		return task, errors.New("failed to create task")
	}

	task.UserID = userID
	task.Title = form.Title
	task.Description = form.Description
	task.Status = "pending"

	return task, nil
}

// All - get all tasks for a user
func (m TaskModel) All(userID int64) ([]Task, error) {
	var tasks []Task
	err := db.GetDB().Select(&tasks, "SELECT * FROM task WHERE user_id = $1 ORDER BY created_at DESC", userID)
	return tasks, err
}

// One - get single task by ID (and verify ownership)
func (m TaskModel) One(taskID int64, userID int64) (Task, error) {
	var task Task
	err := db.GetDB().Get(&task, "SELECT * FROM task WHERE id = $1 AND user_id = $2 LIMIT 1", taskID, userID)
	return task, err
}

// Update - update task title and description
func (m TaskModel) Update(taskID int64, userID int64, form forms.TaskForm) (Task, error) {
	var task Task

	// First check if task exists and belongs to user
	err := db.GetDB().Get(&task, "SELECT * FROM task WHERE id = $1 AND user_id = $2 LIMIT 1", taskID, userID)
	if err != nil {
		return task, errors.New("task not found")
	}

	// Update the task
	err = db.GetDB().QueryRow(
		"UPDATE task SET title = $1, description = $2 WHERE id = $3 AND user_id = $4 RETURNING updated_at",
		form.Title, form.Description, taskID, userID,
	).Scan(&task.UpdatedAt)

	if err != nil {
		return task, errors.New("failed to update task")
	}

	task.Title = form.Title
	task.Description = form.Description

	return task, nil
}

// UpdateStatus - update task status
func (m TaskModel) UpdateStatus(taskID int64, userID int64, form forms.TaskStatusForm) (Task, error) {
	var task Task

	// Check if task exists and belongs to user
	err := db.GetDB().Get(&task, "SELECT * FROM task WHERE id = $1 AND user_id = $2 LIMIT 1", taskID, userID)
	if err != nil {
		return task, errors.New("task not found")
	}

	// Update status
	_, err = db.GetDB().Exec(
		"UPDATE task SET status = $1 WHERE id = $2 AND user_id = $3",
		form.Status, taskID, userID,
	)

	if err != nil {
		return task, errors.New("failed to update task status")
	}

	task.Status = form.Status
	return task, nil
}

// Delete - delete task
func (m TaskModel) Delete(taskID int64, userID int64) error {
	// Check if task exists and belongs to user
	var exists int64
	err := db.GetDB().Get(&exists, "SELECT COUNT(id) FROM task WHERE id = $1 AND user_id = $2", taskID, userID)
	if err != nil || exists == 0 {
		return errors.New("task not found")
	}

	_, err = db.GetDB().Exec("DELETE FROM task WHERE id = $1 AND user_id = $2", taskID, userID)
	if err != nil {
		return errors.New("failed to delete task")
	}

	return nil
}
