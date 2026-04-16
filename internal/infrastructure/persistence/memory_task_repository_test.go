package persistence

import (
	"testing"
	"time"

	"task-management-api/internal/domain/model"
	"task-management-api/internal/domain/repository"
)

func TestMemoryTaskRepository_Create(t *testing.T) {
	repo := NewMemoryTaskRepository()
	tomorrow := time.Now().Add(24 * time.Hour)

	task, _ := model.NewTask("Test Task", "Description", model.StatusPending, tomorrow)

	err := repo.Create(task)
	if err != nil {
		t.Errorf("Create() unexpected error = %v", err)
	}

	// Try to create the same task again
	err = repo.Create(task)
	if err != ErrTaskExists {
		t.Errorf("Create() expected ErrTaskExists, got %v", err)
	}
}

func TestMemoryTaskRepository_FindByID(t *testing.T) {
	repo := NewMemoryTaskRepository()
	tomorrow := time.Now().Add(24 * time.Hour)

	task, _ := model.NewTask("Test Task", "Description", model.StatusPending, tomorrow)
	repo.Create(task)

	// Find existing task
	found, err := repo.FindByID(task.ID)
	if err != nil {
		t.Errorf("FindByID() unexpected error = %v", err)
	}

	if found.ID != task.ID {
		t.Errorf("FindByID() ID = %v, want %v", found.ID, task.ID)
	}

	// Find non-existing task
	_, err = repo.FindByID("non-existing-id")
	if err != ErrTaskNotFound {
		t.Errorf("FindByID() expected ErrTaskNotFound, got %v", err)
	}
}

func TestMemoryTaskRepository_FindAll(t *testing.T) {
	repo := NewMemoryTaskRepository()
	now := time.Now()

	// Create tasks with different due dates and statuses
	task1, _ := model.NewTask("Task 1", "Description 1", model.StatusPending, now.Add(24*time.Hour))
	task2, _ := model.NewTask("Task 2", "Description 2", model.StatusInProgress, now.Add(48*time.Hour))
	task3, _ := model.NewTask("Task 3", "Description 3", model.StatusPending, now.Add(72*time.Hour))

	repo.Create(task1)
	repo.Create(task2)
	repo.Create(task3)

	// Test finding all tasks
	tasks, err := repo.FindAll(nil)
	if err != nil {
		t.Errorf("FindAll() unexpected error = %v", err)
	}

	if len(tasks) != 3 {
		t.Errorf("FindAll() returned %d tasks, want 3", len(tasks))
	}

	// Verify tasks are sorted by due date
	if !tasks[0].DueDate.Before(tasks[1].DueDate) || !tasks[1].DueDate.Before(tasks[2].DueDate) {
		t.Error("FindAll() tasks are not sorted by due date")
	}

	// Test filtering by status
	statusFilter := model.StatusPending
	filter := &repository.TaskFilter{
		Status: &statusFilter,
	}

	filteredTasks, err := repo.FindAll(filter)
	if err != nil {
		t.Errorf("FindAll() with filter unexpected error = %v", err)
	}

	if len(filteredTasks) != 2 {
		t.Errorf("FindAll() with filter returned %d tasks, want 2", len(filteredTasks))
	}

	for _, task := range filteredTasks {
		if task.Status != model.StatusPending {
			t.Errorf("FindAll() with filter returned task with status %v, want PENDING", task.Status)
		}
	}
}

func TestMemoryTaskRepository_FindAll_Pagination(t *testing.T) {
	repo := NewMemoryTaskRepository()
	now := time.Now()

	// Create 5 tasks
	for i := 1; i <= 5; i++ {
		task, _ := model.NewTask("Task", "Description", model.StatusPending, now.Add(time.Duration(i*24)*time.Hour))
		repo.Create(task)
	}

	// Test pagination - page 0, size 2
	filter := &repository.TaskFilter{
		Page:     0,
		PageSize: 2,
	}

	tasks, err := repo.FindAll(filter)
	if err != nil {
		t.Errorf("FindAll() with pagination unexpected error = %v", err)
	}

	if len(tasks) != 2 {
		t.Errorf("FindAll() with pagination returned %d tasks, want 2", len(tasks))
	}

	// Test pagination - page 1, size 2
	filter.Page = 1
	tasks, err = repo.FindAll(filter)
	if err != nil {
		t.Errorf("FindAll() with pagination unexpected error = %v", err)
	}

	if len(tasks) != 2 {
		t.Errorf("FindAll() with pagination returned %d tasks, want 2", len(tasks))
	}

	// Test pagination - page 2, size 2 (last page)
	filter.Page = 2
	tasks, err = repo.FindAll(filter)
	if err != nil {
		t.Errorf("FindAll() with pagination unexpected error = %v", err)
	}

	if len(tasks) != 1 {
		t.Errorf("FindAll() with pagination returned %d tasks, want 1", len(tasks))
	}

	// Test pagination - page beyond available data
	filter.Page = 10
	tasks, err = repo.FindAll(filter)
	if err != nil {
		t.Errorf("FindAll() with pagination unexpected error = %v", err)
	}

	if len(tasks) != 0 {
		t.Errorf("FindAll() with pagination returned %d tasks, want 0", len(tasks))
	}
}

func TestMemoryTaskRepository_Update(t *testing.T) {
	repo := NewMemoryTaskRepository()
	tomorrow := time.Now().Add(24 * time.Hour)

	task, _ := model.NewTask("Test Task", "Description", model.StatusPending, tomorrow)
	repo.Create(task)

	// Update the task
	newTitle := "Updated Task"
	task.Update(&newTitle, nil, nil, nil)

	err := repo.Update(task)
	if err != nil {
		t.Errorf("Update() unexpected error = %v", err)
	}

	// Verify the update
	updated, _ := repo.FindByID(task.ID)
	if updated.Title != newTitle {
		t.Errorf("Update() title = %v, want %v", updated.Title, newTitle)
	}

	// Try to update non-existing task
	nonExistingTask, _ := model.NewTask("Non-existing", "Description", model.StatusPending, tomorrow)
	err = repo.Update(nonExistingTask)
	if err != ErrTaskNotFound {
		t.Errorf("Update() expected ErrTaskNotFound, got %v", err)
	}
}

func TestMemoryTaskRepository_Delete(t *testing.T) {
	repo := NewMemoryTaskRepository()
	tomorrow := time.Now().Add(24 * time.Hour)

	task, _ := model.NewTask("Test Task", "Description", model.StatusPending, tomorrow)
	repo.Create(task)

	// Delete the task
	err := repo.Delete(task.ID)
	if err != nil {
		t.Errorf("Delete() unexpected error = %v", err)
	}

	// Verify deletion
	_, err = repo.FindByID(task.ID)
	if err != ErrTaskNotFound {
		t.Errorf("Delete() task still exists after deletion")
	}

	// Try to delete non-existing task
	err = repo.Delete("non-existing-id")
	if err != ErrTaskNotFound {
		t.Errorf("Delete() expected ErrTaskNotFound, got %v", err)
	}
}

func TestMemoryTaskRepository_Exists(t *testing.T) {
	repo := NewMemoryTaskRepository()
	tomorrow := time.Now().Add(24 * time.Hour)

	task, _ := model.NewTask("Test Task", "Description", model.StatusPending, tomorrow)
	repo.Create(task)

	// Check existing task
	if !repo.Exists(task.ID) {
		t.Error("Exists() returned false for existing task")
	}

	// Check non-existing task
	if repo.Exists("non-existing-id") {
		t.Error("Exists() returned true for non-existing task")
	}
}

func TestMemoryTaskRepository_Concurrency(t *testing.T) {
	repo := NewMemoryTaskRepository()
	tomorrow := time.Now().Add(24 * time.Hour)

	// Test concurrent writes
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(index int) {
			task, _ := model.NewTask("Task", "Description", model.StatusPending, tomorrow)
			repo.Create(task)
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all tasks were created
	tasks, _ := repo.FindAll(nil)
	if len(tasks) != 10 {
		t.Errorf("Concurrent Create() created %d tasks, want 10", len(tasks))
	}
}
