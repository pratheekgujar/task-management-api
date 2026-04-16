package service

import (
	"testing"
	"time"

	"task-management-api/internal/domain/model"
	"task-management-api/internal/domain/repository"
	"task-management-api/internal/infrastructure/persistence"
)

func TestTaskService_CreateTask(t *testing.T) {
	repo := persistence.NewMemoryTaskRepository()
	service := NewTaskService(repo)
	tomorrow := time.Now().Add(24 * time.Hour)

	tests := []struct {
		name        string
		title       string
		description string
		status      model.TaskStatus
		dueDate     time.Time
		wantErr     bool
	}{
		{
			name:        "valid task",
			title:       "Test Task",
			description: "Test Description",
			status:      model.StatusPending,
			dueDate:     tomorrow,
			wantErr:     false,
		},
		{
			name:        "empty title",
			title:       "",
			description: "Test Description",
			status:      model.StatusPending,
			dueDate:     tomorrow,
			wantErr:     true,
		},
		{
			name:        "invalid status",
			title:       "Test Task",
			description: "Test Description",
			status:      "INVALID",
			dueDate:     tomorrow,
			wantErr:     true,
		},
		{
			name:        "past due date",
			title:       "Test Task",
			description: "Test Description",
			status:      model.StatusPending,
			dueDate:     time.Now().Add(-24 * time.Hour),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := service.CreateTask(tt.title, tt.description, tt.status, tt.dueDate)

			if tt.wantErr {
				if err == nil {
					t.Errorf("CreateTask() expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("CreateTask() unexpected error = %v", err)
				return
			}

			if task == nil {
				t.Error("CreateTask() returned nil task")
				return
			}

			if task.ID == "" {
				t.Error("CreateTask() task.ID should not be empty")
			}

			if task.Title != tt.title {
				t.Errorf("CreateTask() task.Title = %v, want %v", task.Title, tt.title)
			}
		})
	}
}

func TestTaskService_GetTask(t *testing.T) {
	repo := persistence.NewMemoryTaskRepository()
	service := NewTaskService(repo)
	tomorrow := time.Now().Add(24 * time.Hour)

	// Create a task
	createdTask, _ := service.CreateTask("Test Task", "Description", model.StatusPending, tomorrow)

	tests := []struct {
		name    string
		id      string
		wantErr bool
		errType error
	}{
		{
			name:    "existing task",
			id:      createdTask.ID,
			wantErr: false,
		},
		{
			name:    "non-existing task",
			id:      "non-existing-id",
			wantErr: true,
			errType: ErrTaskNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := service.GetTask(tt.id)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetTask() expected error but got none")
					return
				}
				if tt.errType != nil && err != tt.errType {
					t.Errorf("GetTask() error = %v, want %v", err, tt.errType)
				}
				return
			}

			if err != nil {
				t.Errorf("GetTask() unexpected error = %v", err)
				return
			}

			if task.ID != tt.id {
				t.Errorf("GetTask() task.ID = %v, want %v", task.ID, tt.id)
			}
		})
	}
}

func TestTaskService_GetAllTasks(t *testing.T) {
	repo := persistence.NewMemoryTaskRepository()
	service := NewTaskService(repo)
	now := time.Now()

	// Create multiple tasks
	service.CreateTask("Task 1", "Description 1", model.StatusPending, now.Add(24*time.Hour))
	service.CreateTask("Task 2", "Description 2", model.StatusInProgress, now.Add(48*time.Hour))
	service.CreateTask("Task 3", "Description 3", model.StatusPending, now.Add(72*time.Hour))

	tests := []struct {
		name      string
		filter    *repository.TaskFilter
		wantCount int
	}{
		{
			name:      "all tasks",
			filter:    nil,
			wantCount: 3,
		},
		{
			name: "filter by status PENDING",
			filter: &repository.TaskFilter{
				Status: statusPtr(model.StatusPending),
			},
			wantCount: 2,
		},
		{
			name: "filter by status IN_PROGRESS",
			filter: &repository.TaskFilter{
				Status: statusPtr(model.StatusInProgress),
			},
			wantCount: 1,
		},
		{
			name: "pagination - page 0, size 2",
			filter: &repository.TaskFilter{
				Page:     0,
				PageSize: 2,
			},
			wantCount: 2,
		},
		{
			name: "pagination - page 1, size 2",
			filter: &repository.TaskFilter{
				Page:     1,
				PageSize: 2,
			},
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks, err := service.GetAllTasks(tt.filter)

			if err != nil {
				t.Errorf("GetAllTasks() unexpected error = %v", err)
				return
			}

			if len(tasks) != tt.wantCount {
				t.Errorf("GetAllTasks() returned %d tasks, want %d", len(tasks), tt.wantCount)
			}

			// Verify tasks are sorted by due date
			for i := 0; i < len(tasks)-1; i++ {
				if tasks[i].DueDate.After(tasks[i+1].DueDate) {
					t.Error("GetAllTasks() tasks are not sorted by due date")
					break
				}
			}
		})
	}
}

func TestTaskService_UpdateTask(t *testing.T) {
	repo := persistence.NewMemoryTaskRepository()
	service := NewTaskService(repo)
	tomorrow := time.Now().Add(24 * time.Hour)

	// Create a task
	createdTask, _ := service.CreateTask("Original Title", "Original Description", model.StatusPending, tomorrow)

	newTitle := "Updated Title"
	newDescription := "Updated Description"
	newStatus := model.StatusInProgress
	newDueDate := time.Now().Add(48 * time.Hour)

	tests := []struct {
		name        string
		id          string
		title       *string
		description *string
		status      *model.TaskStatus
		dueDate     *time.Time
		wantErr     bool
		errType     error
	}{
		{
			name:        "update all fields",
			id:          createdTask.ID,
			title:       &newTitle,
			description: &newDescription,
			status:      &newStatus,
			dueDate:     &newDueDate,
			wantErr:     false,
		},
		{
			name:        "update title only",
			id:          createdTask.ID,
			title:       &newTitle,
			description: nil,
			status:      nil,
			dueDate:     nil,
			wantErr:     false,
		},
		{
			name:        "non-existing task",
			id:          "non-existing-id",
			title:       &newTitle,
			description: nil,
			status:      nil,
			dueDate:     nil,
			wantErr:     true,
			errType:     ErrTaskNotFound,
		},
		{
			name:        "invalid title",
			id:          createdTask.ID,
			title:       stringPtr(""),
			description: nil,
			status:      nil,
			dueDate:     nil,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := service.UpdateTask(tt.id, tt.title, tt.description, tt.status, tt.dueDate)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateTask() expected error but got none")
					return
				}
				if tt.errType != nil && err != tt.errType {
					t.Errorf("UpdateTask() error = %v, want %v", err, tt.errType)
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateTask() unexpected error = %v", err)
				return
			}

			if task == nil {
				t.Error("UpdateTask() returned nil task")
				return
			}

			if tt.title != nil && task.Title != *tt.title {
				t.Errorf("UpdateTask() task.Title = %v, want %v", task.Title, *tt.title)
			}

			if tt.description != nil && task.Description != *tt.description {
				t.Errorf("UpdateTask() task.Description = %v, want %v", task.Description, *tt.description)
			}

			if tt.status != nil && task.Status != *tt.status {
				t.Errorf("UpdateTask() task.Status = %v, want %v", task.Status, *tt.status)
			}

			if tt.dueDate != nil && !task.DueDate.Equal(*tt.dueDate) {
				t.Errorf("UpdateTask() task.DueDate = %v, want %v", task.DueDate, *tt.dueDate)
			}
		})
	}
}

func TestTaskService_DeleteTask(t *testing.T) {
	repo := persistence.NewMemoryTaskRepository()
	service := NewTaskService(repo)
	tomorrow := time.Now().Add(24 * time.Hour)

	// Create a task
	createdTask, _ := service.CreateTask("Test Task", "Description", model.StatusPending, tomorrow)

	tests := []struct {
		name    string
		id      string
		wantErr bool
		errType error
	}{
		{
			name:    "delete existing task",
			id:      createdTask.ID,
			wantErr: false,
		},
		{
			name:    "delete non-existing task",
			id:      "non-existing-id",
			wantErr: true,
			errType: ErrTaskNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.DeleteTask(tt.id)

			if tt.wantErr {
				if err == nil {
					t.Errorf("DeleteTask() expected error but got none")
					return
				}
				if tt.errType != nil && err != tt.errType {
					t.Errorf("DeleteTask() error = %v, want %v", err, tt.errType)
				}
				return
			}

			if err != nil {
				t.Errorf("DeleteTask() unexpected error = %v", err)
				return
			}

			// Verify task is deleted
			_, err = service.GetTask(tt.id)
			if err != ErrTaskNotFound {
				t.Error("DeleteTask() task still exists after deletion")
			}
		})
	}
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func statusPtr(s model.TaskStatus) *model.TaskStatus {
	return &s
}
