package service

import (
	"errors"
	"time"

	"task-management-api/internal/domain/model"
	"task-management-api/internal/domain/repository"
	"task-management-api/internal/infrastructure/persistence"
)

var (
	ErrTaskNotFound = errors.New("task not found")
)

// TaskService defines the interface for task business logic
type TaskService interface {
	CreateTask(title, description string, status model.TaskStatus, dueDate time.Time) (*model.Task, error)
	GetTask(id string) (*model.Task, error)
	GetAllTasks(filter *repository.TaskFilter) ([]*model.Task, error)
	UpdateTask(id string, title, description *string, status *model.TaskStatus, dueDate *time.Time) (*model.Task, error)
	DeleteTask(id string) error
}

// taskService implements TaskService
type taskService struct {
	repo repository.TaskRepository
}

// NewTaskService creates a new task service
func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{
		repo: repo,
	}
}

// CreateTask creates a new task with validation
func (s *taskService) CreateTask(title, description string, status model.TaskStatus, dueDate time.Time) (*model.Task, error) {
	// Create task with domain validation
	task, err := model.NewTask(title, description, status, dueDate)
	if err != nil {
		return nil, err
	}

	// Persist the task
	if err := s.repo.Create(task); err != nil {
		return nil, err
	}

	return task, nil
}

// GetTask retrieves a task by ID
func (s *taskService) GetTask(id string) (*model.Task, error) {
	task, err := s.repo.FindByID(id)
	if err != nil {
		if err == persistence.ErrTaskNotFound {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	return task, nil
}

// GetAllTasks retrieves all tasks with optional filtering and pagination
func (s *taskService) GetAllTasks(filter *repository.TaskFilter) ([]*model.Task, error) {
	return s.repo.FindAll(filter)
}

// UpdateTask updates an existing task
func (s *taskService) UpdateTask(id string, title, description *string, status *model.TaskStatus, dueDate *time.Time) (*model.Task, error) {
	// Retrieve existing task
	task, err := s.repo.FindByID(id)
	if err != nil {
		if err == persistence.ErrTaskNotFound {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	// Update task with domain validation
	if err := task.Update(title, description, status, dueDate); err != nil {
		return nil, err
	}

	// Persist the updated task
	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	return task, nil
}

// DeleteTask deletes a task by ID
func (s *taskService) DeleteTask(id string) error {
	err := s.repo.Delete(id)
	if err != nil {
		if err == persistence.ErrTaskNotFound {
			return ErrTaskNotFound
		}
		return err
	}

	return nil
}
