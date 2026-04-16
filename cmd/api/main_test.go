package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"task-management-api/internal/domain/model"
	"task-management-api/internal/domain/service"
	"task-management-api/internal/infrastructure/persistence"
	"task-management-api/internal/interfaces/http/dto"
	"task-management-api/internal/interfaces/http/handler"
	"task-management-api/internal/interfaces/http/router"
)

// Integration tests for the entire API

func setupTestServer() *httptest.Server {
	repo := persistence.NewMemoryTaskRepository()
	taskService := service.NewTaskService(repo)
	taskHandler := handler.NewTaskHandler(taskService)
	appRouter := router.NewRouter(taskHandler)

	return httptest.NewServer(appRouter)
}

func TestIntegration_CreateAndGetTask(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")

	// Create a task
	createReq := dto.CreateTaskRequest{
		Title:       "Integration Test Task",
		Description: "Testing end-to-end flow",
		Status:      model.StatusPending,
		DueDate:     tomorrow,
	}

	body, _ := json.Marshal(createReq)
	resp, err := http.Post(server.URL+"/tasks", "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to create task: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Create task status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	var createdTask dto.TaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&createdTask); err != nil {
		t.Fatalf("Failed to decode create response: %v", err)
	}

	// Get the created task
	resp, err = http.Get(server.URL + "/tasks/" + createdTask.ID)
	if err != nil {
		t.Fatalf("Failed to get task: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Get task status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var retrievedTask dto.TaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&retrievedTask); err != nil {
		t.Fatalf("Failed to decode get response: %v", err)
	}

	if retrievedTask.ID != createdTask.ID {
		t.Errorf("Retrieved task ID = %v, want %v", retrievedTask.ID, createdTask.ID)
	}

	if retrievedTask.Title != createReq.Title {
		t.Errorf("Retrieved task title = %v, want %v", retrievedTask.Title, createReq.Title)
	}
}

func TestIntegration_UpdateTask(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")

	// Create a task
	createReq := dto.CreateTaskRequest{
		Title:       "Original Title",
		Description: "Original Description",
		Status:      model.StatusPending,
		DueDate:     tomorrow,
	}

	body, _ := json.Marshal(createReq)
	resp, _ := http.Post(server.URL+"/tasks", "application/json", bytes.NewBuffer(body))
	var createdTask dto.TaskResponse
	json.NewDecoder(resp.Body).Decode(&createdTask)
	resp.Body.Close()

	// Update the task
	newTitle := "Updated Title"
	newStatus := model.StatusInProgress
	updateReq := dto.UpdateTaskRequest{
		Title:  &newTitle,
		Status: &newStatus,
	}

	body, _ = json.Marshal(updateReq)
	req, _ := http.NewRequest(http.MethodPut, server.URL+"/tasks/"+createdTask.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to update task: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Update task status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var updatedTask dto.TaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&updatedTask); err != nil {
		t.Fatalf("Failed to decode update response: %v", err)
	}

	if updatedTask.Title != newTitle {
		t.Errorf("Updated task title = %v, want %v", updatedTask.Title, newTitle)
	}

	if updatedTask.Status != newStatus {
		t.Errorf("Updated task status = %v, want %v", updatedTask.Status, newStatus)
	}
}

func TestIntegration_DeleteTask(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")

	// Create a task
	createReq := dto.CreateTaskRequest{
		Title:       "Task to Delete",
		Description: "This task will be deleted",
		Status:      model.StatusPending,
		DueDate:     tomorrow,
	}

	body, _ := json.Marshal(createReq)
	resp, _ := http.Post(server.URL+"/tasks", "application/json", bytes.NewBuffer(body))
	var createdTask dto.TaskResponse
	json.NewDecoder(resp.Body).Decode(&createdTask)
	resp.Body.Close()

	// Delete the task
	req, _ := http.NewRequest(http.MethodDelete, server.URL+"/tasks/"+createdTask.ID, nil)
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to delete task: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Delete task status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}

	// Verify task is deleted
	resp, _ = http.Get(server.URL + "/tasks/" + createdTask.ID)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Get deleted task status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestIntegration_GetAllTasks(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	now := time.Now()

	// Create multiple tasks
	tasks := []dto.CreateTaskRequest{
		{
			Title:       "Task 1",
			Description: "Description 1",
			Status:      model.StatusPending,
			DueDate:     now.Add(24 * time.Hour).Format("2006-01-02"),
		},
		{
			Title:       "Task 2",
			Description: "Description 2",
			Status:      model.StatusInProgress,
			DueDate:     now.Add(48 * time.Hour).Format("2006-01-02"),
		},
		{
			Title:       "Task 3",
			Description: "Description 3",
			Status:      model.StatusPending,
			DueDate:     now.Add(72 * time.Hour).Format("2006-01-02"),
		},
	}

	for _, task := range tasks {
		body, _ := json.Marshal(task)
		resp, _ := http.Post(server.URL+"/tasks", "application/json", bytes.NewBuffer(body))
		resp.Body.Close()
	}

	// Get all tasks
	resp, err := http.Get(server.URL + "/tasks")
	if err != nil {
		t.Fatalf("Failed to get all tasks: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Get all tasks status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var allTasks []*dto.TaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&allTasks); err != nil {
		t.Fatalf("Failed to decode get all response: %v", err)
	}

	if len(allTasks) != 3 {
		t.Errorf("Get all tasks returned %d tasks, want 3", len(allTasks))
	}

	// Verify tasks are sorted by due date
	for i := 0; i < len(allTasks)-1; i++ {
		date1, _ := time.Parse("2006-01-02", allTasks[i].DueDate)
		date2, _ := time.Parse("2006-01-02", allTasks[i+1].DueDate)
		if date1.After(date2) {
			t.Error("Tasks are not sorted by due date")
			break
		}
	}
}

func TestIntegration_FilterByStatus(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	now := time.Now()

	// Create tasks with different statuses
	tasks := []dto.CreateTaskRequest{
		{
			Title:   "Pending Task 1",
			Status:  model.StatusPending,
			DueDate: now.Add(24 * time.Hour).Format("2006-01-02"),
		},
		{
			Title:   "In Progress Task",
			Status:  model.StatusInProgress,
			DueDate: now.Add(48 * time.Hour).Format("2006-01-02"),
		},
		{
			Title:   "Pending Task 2",
			Status:  model.StatusPending,
			DueDate: now.Add(72 * time.Hour).Format("2006-01-02"),
		},
	}

	for _, task := range tasks {
		body, _ := json.Marshal(task)
		resp, _ := http.Post(server.URL+"/tasks", "application/json", bytes.NewBuffer(body))
		resp.Body.Close()
	}

	// Filter by PENDING status
	resp, err := http.Get(server.URL + "/tasks?status=PENDING")
	if err != nil {
		t.Fatalf("Failed to get filtered tasks: %v", err)
	}
	defer resp.Body.Close()

	var filteredTasks []*dto.TaskResponse
	json.NewDecoder(resp.Body).Decode(&filteredTasks)

	if len(filteredTasks) != 2 {
		t.Errorf("Filter by PENDING returned %d tasks, want 2", len(filteredTasks))
	}

	for _, task := range filteredTasks {
		if task.Status != model.StatusPending {
			t.Errorf("Filtered task has status %v, want PENDING", task.Status)
		}
	}
}

func TestIntegration_Pagination(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	now := time.Now()

	// Create 5 tasks
	for i := 1; i <= 5; i++ {
		task := dto.CreateTaskRequest{
			Title:   "Task",
			Status:  model.StatusPending,
			DueDate: now.Add(time.Duration(i*24) * time.Hour).Format("2006-01-02"),
		}
		body, _ := json.Marshal(task)
		resp, _ := http.Post(server.URL+"/tasks", "application/json", bytes.NewBuffer(body))
		resp.Body.Close()
	}

	// Get first page (2 items)
	resp, _ := http.Get(server.URL + "/tasks?page=0&page_size=2")
	var page1 []*dto.TaskResponse
	json.NewDecoder(resp.Body).Decode(&page1)
	resp.Body.Close()

	if len(page1) != 2 {
		t.Errorf("Page 1 returned %d tasks, want 2", len(page1))
	}

	// Get second page (2 items)
	resp, _ = http.Get(server.URL + "/tasks?page=1&page_size=2")
	var page2 []*dto.TaskResponse
	json.NewDecoder(resp.Body).Decode(&page2)
	resp.Body.Close()

	if len(page2) != 2 {
		t.Errorf("Page 2 returned %d tasks, want 2", len(page2))
	}

	// Get third page (1 item)
	resp, _ = http.Get(server.URL + "/tasks?page=2&page_size=2")
	var page3 []*dto.TaskResponse
	json.NewDecoder(resp.Body).Decode(&page3)
	resp.Body.Close()

	if len(page3) != 1 {
		t.Errorf("Page 3 returned %d tasks, want 1", len(page3))
	}
}

func TestIntegration_HealthCheck(t *testing.T) {
	server := setupTestServer()
	defer server.Close()

	resp, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatalf("Failed to call health check: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Health check status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}
