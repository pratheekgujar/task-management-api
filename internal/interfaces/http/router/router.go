package router

import (
	"net/http"
	"strings"

	"task-management-api/internal/interfaces/http/handler"
)

// Router handles HTTP routing
type Router struct {
	taskHandler *handler.TaskHandler
}

// NewRouter creates a new router
func NewRouter(taskHandler *handler.TaskHandler) *Router {
	return &Router{
		taskHandler: taskHandler,
	}
}

// ServeHTTP implements the http.Handler interface
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Add CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Handle preflight requests
	if req.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	path := req.URL.Path

	// Route to appropriate handler
	switch {
	case path == "/tasks" && req.Method == http.MethodPost:
		r.taskHandler.CreateTask(w, req)
	case path == "/tasks" && req.Method == http.MethodGet:
		r.taskHandler.GetAllTasks(w, req)
	case strings.HasPrefix(path, "/tasks/") && req.Method == http.MethodGet:
		r.taskHandler.GetTask(w, req)
	case strings.HasPrefix(path, "/tasks/") && req.Method == http.MethodPut:
		r.taskHandler.UpdateTask(w, req)
	case strings.HasPrefix(path, "/tasks/") && req.Method == http.MethodDelete:
		r.taskHandler.DeleteTask(w, req)
	case path == "/health" && req.Method == http.MethodGet:
		r.healthCheck(w, req)
	default:
		http.NotFound(w, req)
	}
}

// healthCheck handles GET /health
func (r *Router) healthCheck(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy"}`))
}
