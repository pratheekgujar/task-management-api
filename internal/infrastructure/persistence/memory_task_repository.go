package persistence

import (
	"errors"
	"sort"
	"sync"

	"task-management-api/internal/domain/model"
	"task-management-api/internal/domain/repository"
)

var (
	ErrTaskNotFound = errors.New("task not found")
	ErrTaskExists   = errors.New("task already exists")
)

// MemoryTaskRepository implements TaskRepository using in-memory storage
type MemoryTaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*model.Task
}

// NewMemoryTaskRepository creates a new in-memory task repository
func NewMemoryTaskRepository() *MemoryTaskRepository {
	return &MemoryTaskRepository{
		tasks: make(map[string]*model.Task),
	}
}

// Create stores a new task
func (r *MemoryTaskRepository) Create(task *model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[task.ID]; exists {
		return ErrTaskExists
	}

	// Create a copy to avoid external modifications
	taskCopy := *task
	r.tasks[task.ID] = &taskCopy
	return nil
}

// FindByID retrieves a task by its ID
func (r *MemoryTaskRepository) FindByID(id string) (*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	task, exists := r.tasks[id]
	if !exists {
		return nil, ErrTaskNotFound
	}

	// Return a copy to avoid external modifications
	taskCopy := *task
	return &taskCopy, nil
}

// FindAll retrieves all tasks with optional filtering and pagination
func (r *MemoryTaskRepository) FindAll(filter *repository.TaskFilter) ([]*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Collect all tasks
	tasks := make([]*model.Task, 0, len(r.tasks))
	for _, task := range r.tasks {
		// Apply status filter if provided
		if filter != nil && filter.Status != nil && task.Status != *filter.Status {
			continue
		}
		taskCopy := *task
		tasks = append(tasks, &taskCopy)
	}

	// Sort by due date (ascending)
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].DueDate.Before(tasks[j].DueDate)
	})

	// Apply pagination if provided
	if filter != nil && filter.PageSize > 0 {
		start := filter.Page * filter.PageSize
		if start >= len(tasks) {
			return []*model.Task{}, nil
		}

		end := start + filter.PageSize
		if end > len(tasks) {
			end = len(tasks)
		}

		return tasks[start:end], nil
	}

	return tasks, nil
}

// Update updates an existing task
func (r *MemoryTaskRepository) Update(task *model.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[task.ID]; !exists {
		return ErrTaskNotFound
	}

	// Create a copy to avoid external modifications
	taskCopy := *task
	r.tasks[task.ID] = &taskCopy
	return nil
}

// Delete removes a task by its ID
func (r *MemoryTaskRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.tasks[id]; !exists {
		return ErrTaskNotFound
	}

	delete(r.tasks, id)
	return nil
}

// Exists checks if a task exists by its ID
func (r *MemoryTaskRepository) Exists(id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.tasks[id]
	return exists
}
