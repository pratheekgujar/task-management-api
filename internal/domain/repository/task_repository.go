package repository

import (
	"task-management-api/internal/domain/model"
)

// TaskRepository defines the interface for task persistence operations
type TaskRepository interface {
	// Create stores a new task
	Create(task *model.Task) error

	// FindByID retrieves a task by its ID
	FindByID(id string) (*model.Task, error)

	// FindAll retrieves all tasks with optional filtering and pagination
	FindAll(filter *TaskFilter) ([]*model.Task, error)

	// Update updates an existing task
	Update(task *model.Task) error

	// Delete removes a task by its ID
	Delete(id string) error

	// Exists checks if a task exists by its ID
	Exists(id string) bool
}

// TaskFilter represents filtering and pagination options for task queries
type TaskFilter struct {
	Status   *model.TaskStatus
	Page     int
	PageSize int
}
