package model

import (
	"testing"
	"time"
)

func TestNewTask(t *testing.T) {
	tomorrow := time.Now().Add(24 * time.Hour)

	tests := []struct {
		name        string
		title       string
		description string
		status      TaskStatus
		dueDate     time.Time
		wantErr     bool
		errMsg      string
	}{
		{
			name:        "valid task with all fields",
			title:       "Test Task",
			description: "Test Description",
			status:      StatusPending,
			dueDate:     tomorrow,
			wantErr:     false,
		},
		{
			name:        "valid task with default status",
			title:       "Test Task",
			description: "Test Description",
			status:      "",
			dueDate:     tomorrow,
			wantErr:     false,
		},
		{
			name:        "empty title",
			title:       "",
			description: "Test Description",
			status:      StatusPending,
			dueDate:     tomorrow,
			wantErr:     true,
			errMsg:      "title is required",
		},
		{
			name:        "title too long",
			title:       string(make([]byte, 201)),
			description: "Test Description",
			status:      StatusPending,
			dueDate:     tomorrow,
			wantErr:     true,
			errMsg:      "title must not exceed 200 characters",
		},
		{
			name:        "invalid status",
			title:       "Test Task",
			description: "Test Description",
			status:      "INVALID",
			dueDate:     tomorrow,
			wantErr:     true,
			errMsg:      "invalid status: must be PENDING, IN_PROGRESS, or DONE",
		},
		{
			name:        "zero due date",
			title:       "Test Task",
			description: "Test Description",
			status:      StatusPending,
			dueDate:     time.Time{},
			wantErr:     true,
			errMsg:      "due_date is required",
		},
		{
			name:        "past due date",
			title:       "Test Task",
			description: "Test Description",
			status:      StatusPending,
			dueDate:     time.Now().Add(-24 * time.Hour),
			wantErr:     true,
			errMsg:      "due_date must be in the future",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewTask(tt.title, tt.description, tt.status, tt.dueDate)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewTask() expected error but got none")
					return
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("NewTask() error = %v, want %v", err.Error(), tt.errMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("NewTask() unexpected error = %v", err)
				return
			}

			if task.ID == "" {
				t.Error("NewTask() task.ID should not be empty")
			}

			if task.Title != tt.title {
				t.Errorf("NewTask() task.Title = %v, want %v", task.Title, tt.title)
			}

			if task.Description != tt.description {
				t.Errorf("NewTask() task.Description = %v, want %v", task.Description, tt.description)
			}

			expectedStatus := tt.status
			if expectedStatus == "" {
				expectedStatus = StatusPending
			}
			if task.Status != expectedStatus {
				t.Errorf("NewTask() task.Status = %v, want %v", task.Status, expectedStatus)
			}

			if !task.DueDate.Equal(tt.dueDate) {
				t.Errorf("NewTask() task.DueDate = %v, want %v", task.DueDate, tt.dueDate)
			}

			if task.CreatedAt.IsZero() {
				t.Error("NewTask() task.CreatedAt should not be zero")
			}

			if task.UpdatedAt.IsZero() {
				t.Error("NewTask() task.UpdatedAt should not be zero")
			}
		})
	}
}

func TestTask_Update(t *testing.T) {
	tomorrow := time.Now().Add(24 * time.Hour)

	newTitle := "Updated Title"
	newDescription := "Updated Description"
	newStatus := StatusInProgress
	newDueDate := time.Now().Add(48 * time.Hour)

	tests := []struct {
		name        string
		title       *string
		description *string
		status      *TaskStatus
		dueDate     *time.Time
		wantErr     bool
		errMsg      string
	}{
		{
			name:        "update all fields",
			title:       &newTitle,
			description: &newDescription,
			status:      &newStatus,
			dueDate:     &newDueDate,
			wantErr:     false,
		},
		{
			name:        "update title only",
			title:       &newTitle,
			description: nil,
			status:      nil,
			dueDate:     nil,
			wantErr:     false,
		},
		{
			name:        "invalid title",
			title:       stringPtr(""),
			description: nil,
			status:      nil,
			dueDate:     nil,
			wantErr:     true,
			errMsg:      "title is required",
		},
		{
			name:        "invalid status",
			title:       nil,
			description: nil,
			status:      taskStatusPtr("INVALID"),
			dueDate:     nil,
			wantErr:     true,
			errMsg:      "invalid status: must be PENDING, IN_PROGRESS, or DONE",
		},
		{
			name:        "past due date",
			title:       nil,
			description: nil,
			status:      nil,
			dueDate:     timePtr(time.Now().Add(-24 * time.Hour)),
			wantErr:     true,
			errMsg:      "due_date must be in the future",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh task for each test
			testTask, _ := NewTask("Original Title", "Original Description", StatusPending, tomorrow)
			originalUpdatedAt := testTask.UpdatedAt
			time.Sleep(10 * time.Millisecond)

			err := testTask.Update(tt.title, tt.description, tt.status, tt.dueDate)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Update() expected error but got none")
					return
				}
				if tt.errMsg != "" && err.Error() != tt.errMsg {
					t.Errorf("Update() error = %v, want %v", err.Error(), tt.errMsg)
				}
				return
			}

			if err != nil {
				t.Errorf("Update() unexpected error = %v", err)
				return
			}

			if tt.title != nil && testTask.Title != *tt.title {
				t.Errorf("Update() task.Title = %v, want %v", testTask.Title, *tt.title)
			}

			if tt.description != nil && testTask.Description != *tt.description {
				t.Errorf("Update() task.Description = %v, want %v", testTask.Description, *tt.description)
			}

			if tt.status != nil && testTask.Status != *tt.status {
				t.Errorf("Update() task.Status = %v, want %v", testTask.Status, *tt.status)
			}

			if tt.dueDate != nil && !testTask.DueDate.Equal(*tt.dueDate) {
				t.Errorf("Update() task.DueDate = %v, want %v", testTask.DueDate, *tt.dueDate)
			}

			if !testTask.UpdatedAt.After(originalUpdatedAt) {
				t.Error("Update() task.UpdatedAt should be updated")
			}
		})
	}
}

func TestValidateStatus(t *testing.T) {
	tests := []struct {
		name    string
		status  TaskStatus
		wantErr bool
	}{
		{"valid PENDING", StatusPending, false},
		{"valid IN_PROGRESS", StatusInProgress, false},
		{"valid DONE", StatusDone, false},
		{"invalid status", "INVALID", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStatus(tt.status)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateStatus() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsValidStatus(t *testing.T) {
	tests := []struct {
		name   string
		status string
		want   bool
	}{
		{"valid PENDING", "PENDING", true},
		{"valid IN_PROGRESS", "IN_PROGRESS", true},
		{"valid DONE", "DONE", true},
		{"invalid status", "INVALID", false},
		{"empty status", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidStatus(tt.status); got != tt.want {
				t.Errorf("IsValidStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func taskStatusPtr(s TaskStatus) *TaskStatus {
	return &s
}

func timePtr(t time.Time) *time.Time {
	return &t
}
