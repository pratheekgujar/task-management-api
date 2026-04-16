package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"task-management-api/internal/domain/model"
	"task-management-api/internal/domain/repository"
	"task-management-api/internal/domain/service"
	"task-management-api/internal/interfaces/http/dto"
)

// TaskHandler handles HTTP requests for task operations
type TaskHandler struct {
	service service.TaskService
}

// NewTaskHandler creates a new task handler
func NewTaskHandler(service service.TaskService) *TaskHandler {
	return &TaskHandler{
		service: service,
	}
}

// CreateTask handles POST /tasks
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	// Parse due date
	dueDate, err := time.Parse("2006-01-02", req.DueDate)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid due_date format", "Expected format: YYYY-MM-DD")
		return
	}

	// Create task
	task, err := h.service.CreateTask(req.Title, req.Description, req.Status, dueDate)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Failed to create task", err.Error())
		return
	}

	respondWithJSON(w, http.StatusCreated, dto.ToTaskResponse(task))
}

// GetTask handles GET /tasks/{id}
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := extractIDFromPath(r.URL.Path, "/tasks/")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID", "")
		return
	}

	task, err := h.service.GetTask(id)
	if err != nil {
		if err == service.ErrTaskNotFound {
			respondWithError(w, http.StatusNotFound, "Task not found", "")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve task", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, dto.ToTaskResponse(task))
}

// GetAllTasks handles GET /tasks
func (h *TaskHandler) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters for filtering and pagination
	query := r.URL.Query()

	var filter *repository.TaskFilter

	// Check for status filter
	statusParam := query.Get("status")
	if statusParam != "" {
		if !model.IsValidStatus(statusParam) {
			respondWithError(w, http.StatusBadRequest, "Invalid status", "Status must be PENDING, IN_PROGRESS, or DONE")
			return
		}
		status := model.TaskStatus(statusParam)
		filter = &repository.TaskFilter{
			Status: &status,
		}
	}

	// Check for pagination parameters
	pageParam := query.Get("page")
	pageSizeParam := query.Get("page_size")

	if pageParam != "" || pageSizeParam != "" {
		if filter == nil {
			filter = &repository.TaskFilter{}
		}

		if pageParam != "" {
			page, err := strconv.Atoi(pageParam)
			if err != nil || page < 0 {
				respondWithError(w, http.StatusBadRequest, "Invalid page parameter", "Page must be a non-negative integer")
				return
			}
			filter.Page = page
		}

		if pageSizeParam != "" {
			pageSize, err := strconv.Atoi(pageSizeParam)
			if err != nil || pageSize <= 0 {
				respondWithError(w, http.StatusBadRequest, "Invalid page_size parameter", "Page size must be a positive integer")
				return
			}
			filter.PageSize = pageSize
		}
	}

	tasks, err := h.service.GetAllTasks(filter)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve tasks", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, dto.ToTaskResponseList(tasks))
}

// UpdateTask handles PUT /tasks/{id}
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := extractIDFromPath(r.URL.Path, "/tasks/")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID", "")
		return
	}

	var req dto.UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err.Error())
		return
	}

	// Parse due date if provided
	var dueDate *time.Time
	if req.DueDate != nil {
		parsed, err := time.Parse("2006-01-02", *req.DueDate)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid due_date format", "Expected format: YYYY-MM-DD")
			return
		}
		dueDate = &parsed
	}

	// Update task
	task, err := h.service.UpdateTask(id, req.Title, req.Description, req.Status, dueDate)
	if err != nil {
		if err == service.ErrTaskNotFound {
			respondWithError(w, http.StatusNotFound, "Task not found", "")
			return
		}
		respondWithError(w, http.StatusBadRequest, "Failed to update task", err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, dto.ToTaskResponse(task))
}

// DeleteTask handles DELETE /tasks/{id}
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := extractIDFromPath(r.URL.Path, "/tasks/")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID", "")
		return
	}

	err := h.service.DeleteTask(id)
	if err != nil {
		if err == service.ErrTaskNotFound {
			respondWithError(w, http.StatusNotFound, "Task not found", "")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to delete task", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Helper functions

func respondWithJSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func respondWithError(w http.ResponseWriter, statusCode int, error string, message string) {
	respondWithJSON(w, statusCode, dto.ErrorResponse{
		Error:   error,
		Message: message,
	})
}

func extractIDFromPath(path string, prefix string) string {
	if len(path) <= len(prefix) {
		return ""
	}
	return path[len(prefix):]
}
