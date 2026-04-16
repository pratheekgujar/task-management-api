package handler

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
)

func setupTestHandler() *TaskHandler {
	repo := persistence.NewMemoryTaskRepository()
	svc := service.NewTaskService(repo)
	return NewTaskHandler(svc)
}

func TestTaskHandler_CreateTask(t *testing.T) {
	handler := setupTestHandler()
	tomorrow := time.Now().Add(24 * time.Hour).Format("2006-01-02")

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name: "valid task",
			requestBody: dto.CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
				Status:      model.StatusPending,
				DueDate:     tomorrow,
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "missing title",
			requestBody: dto.CreateTaskRequest{
				Description: "Test Description",
				Status:      model.StatusPending,
				DueDate:     tomorrow,
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "invalid due date format",
			requestBody: dto.CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
				Status:      model.StatusPending,
				DueDate:     "invalid-date",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid request body",
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			var err error

			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tt.requestBody)
				if err != nil {
					t.Fatalf("Failed to marshal request body: %v", err)
				}
			}

			req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.CreateTask(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("CreateTask() status = %d, want %d", w.Code, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusCreated {
				var response dto.TaskResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if response.ID == "" {
					t.Error("CreateTask() response.ID should not be empty")
				}
			}
		})
	}
}

func TestTaskHandler_GetTask(t *testing.T) {
	handler := setupTestHandler()
	tomorrow := time.Now().Add(24 * time.Hour)

	// Create a task first
	task, _ := handler.service.CreateTask("Test Task", "Description", model.StatusPending, tomorrow)

	tests := []struct {
		name           string
		taskID         string
		expectedStatus int
	}{
		{
			name:           "existing task",
			taskID:         task.ID,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "non-existing task",
			taskID:         "non-existing-id",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "empty task ID",
			taskID:         "",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/tasks/"+tt.taskID, nil)
			w := httptest.NewRecorder()

			handler.GetTask(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("GetTask() status = %d, want %d", w.Code, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusOK {
				var response dto.TaskResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if response.ID != tt.taskID {
					t.Errorf("GetTask() response.ID = %v, want %v", response.ID, tt.taskID)
				}
			}
		})
	}
}

func TestTaskHandler_GetAllTasks(t *testing.T) {
	handler := setupTestHandler()
	now := time.Now()

	// Create multiple tasks
	handler.service.CreateTask("Task 1", "Description 1", model.StatusPending, now.Add(24*time.Hour))
	handler.service.CreateTask("Task 2", "Description 2", model.StatusInProgress, now.Add(48*time.Hour))
	handler.service.CreateTask("Task 3", "Description 3", model.StatusPending, now.Add(72*time.Hour))

	tests := []struct {
		name           string
		queryParams    string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "all tasks",
			queryParams:    "",
			expectedStatus: http.StatusOK,
			expectedCount:  3,
		},
		{
			name:           "filter by status PENDING",
			queryParams:    "?status=PENDING",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "filter by status IN_PROGRESS",
			queryParams:    "?status=IN_PROGRESS",
			expectedStatus: http.StatusOK,
			expectedCount:  1,
		},
		{
			name:           "pagination - page 0, size 2",
			queryParams:    "?page=0&page_size=2",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "pagination - page 1, size 2",
			queryParams:    "?page=1&page_size=2",
			expectedStatus: http.StatusOK,
			expectedCount:  1,
		},
		{
			name:           "invalid status",
			queryParams:    "?status=INVALID",
			expectedStatus: http.StatusBadRequest,
			expectedCount:  0,
		},
		{
			name:           "invalid page",
			queryParams:    "?page=invalid",
			expectedStatus: http.StatusBadRequest,
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/tasks"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			handler.GetAllTasks(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("GetAllTasks() status = %d, want %d", w.Code, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusOK {
				var response []*dto.TaskResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if len(response) != tt.expectedCount {
					t.Errorf("GetAllTasks() returned %d tasks, want %d", len(response), tt.expectedCount)
				}
			}
		})
	}
}

func TestTaskHandler_UpdateTask(t *testing.T) {
	handler := setupTestHandler()
	tomorrow := time.Now().Add(24 * time.Hour)

	// Create a task first
	task, _ := handler.service.CreateTask("Original Title", "Original Description", model.StatusPending, tomorrow)

	newTitle := "Updated Title"
	newDueDate := time.Now().Add(48 * time.Hour).Format("2006-01-02")

	tests := []struct {
		name           string
		taskID         string
		requestBody    interface{}
		expectedStatus int
	}{
		{
			name:   "update title",
			taskID: task.ID,
			requestBody: dto.UpdateTaskRequest{
				Title: &newTitle,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "update due date",
			taskID: task.ID,
			requestBody: dto.UpdateTaskRequest{
				DueDate: &newDueDate,
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:   "non-existing task",
			taskID: "non-existing-id",
			requestBody: dto.UpdateTaskRequest{
				Title: &newTitle,
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid request body",
			taskID:         task.ID,
			requestBody:    "invalid json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:   "invalid due date format",
			taskID: task.ID,
			requestBody: dto.UpdateTaskRequest{
				DueDate: stringPtr("invalid-date"),
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			var err error

			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, err = json.Marshal(tt.requestBody)
				if err != nil {
					t.Fatalf("Failed to marshal request body: %v", err)
				}
			}

			req := httptest.NewRequest(http.MethodPut, "/tasks/"+tt.taskID, bytes.NewBuffer(body))
			w := httptest.NewRecorder()

			handler.UpdateTask(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("UpdateTask() status = %d, want %d", w.Code, tt.expectedStatus)
			}

			if tt.expectedStatus == http.StatusOK {
				var response dto.TaskResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if response.ID != tt.taskID {
					t.Errorf("UpdateTask() response.ID = %v, want %v", response.ID, tt.taskID)
				}
			}
		})
	}
}

func TestTaskHandler_DeleteTask(t *testing.T) {
	handler := setupTestHandler()
	tomorrow := time.Now().Add(24 * time.Hour)

	// Create a task first
	task, _ := handler.service.CreateTask("Test Task", "Description", model.StatusPending, tomorrow)

	tests := []struct {
		name           string
		taskID         string
		expectedStatus int
	}{
		{
			name:           "delete existing task",
			taskID:         task.ID,
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "delete non-existing task",
			taskID:         "non-existing-id",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "empty task ID",
			taskID:         "",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, "/tasks/"+tt.taskID, nil)
			w := httptest.NewRecorder()

			handler.DeleteTask(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("DeleteTask() status = %d, want %d", w.Code, tt.expectedStatus)
			}
		})
	}
}

// Helper function
func stringPtr(s string) *string {
	return &s
}
