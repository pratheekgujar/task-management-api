package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	StatusPending    TaskStatus = "PENDING"
	StatusInProgress TaskStatus = "IN_PROGRESS"
	StatusDone       TaskStatus = "DONE"
)

// Task represents a task entity in the domain
type Task struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	DueDate     time.Time  `json:"due_date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// NewTask creates a new task with validation
func NewTask(title, description string, status TaskStatus, dueDate time.Time) (*Task, error) {
	if err := ValidateTitle(title); err != nil {
		return nil, err
	}

	if err := ValidateDueDate(dueDate); err != nil {
		return nil, err
	}

	if status == "" {
		status = StatusPending
	}

	if err := ValidateStatus(status); err != nil {
		return nil, err
	}

	now := time.Now()
	return &Task{
		ID:          uuid.New().String(),
		Title:       title,
		Description: description,
		Status:      status,
		DueDate:     dueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// Update updates task fields with validation
func (t *Task) Update(title, description *string, status *TaskStatus, dueDate *time.Time) error {
	if title != nil {
		if err := ValidateTitle(*title); err != nil {
			return err
		}
		t.Title = *title
	}

	if description != nil {
		t.Description = *description
	}

	if status != nil {
		if err := ValidateStatus(*status); err != nil {
			return err
		}
		t.Status = *status
	}

	if dueDate != nil {
		if err := ValidateDueDate(*dueDate); err != nil {
			return err
		}
		t.DueDate = *dueDate
	}

	t.UpdatedAt = time.Now()
	return nil
}

// ValidateTitle validates the task title
func ValidateTitle(title string) error {
	if title == "" {
		return errors.New("title is required")
	}
	if len(title) > 200 {
		return errors.New("title must not exceed 200 characters")
	}
	return nil
}

// ValidateStatus validates the task status
func ValidateStatus(status TaskStatus) error {
	switch status {
	case StatusPending, StatusInProgress, StatusDone:
		return nil
	default:
		return errors.New("invalid status: must be PENDING, IN_PROGRESS, or DONE")
	}
}

// ValidateDueDate validates the due date
func ValidateDueDate(dueDate time.Time) error {
	if dueDate.IsZero() {
		return errors.New("due_date is required")
	}
	// Bonus: Validate that due date is in the future
	if dueDate.Before(time.Now().Truncate(24 * time.Hour)) {
		return errors.New("due_date must be in the future")
	}
	return nil
}

// IsValidStatus checks if a status string is valid
func IsValidStatus(status string) bool {
	return status == string(StatusPending) ||
		status == string(StatusInProgress) ||
		status == string(StatusDone)
}
