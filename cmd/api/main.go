package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"task-management-api/internal/domain/service"
	"task-management-api/internal/infrastructure/persistence"
	"task-management-api/internal/interfaces/http/handler"
	"task-management-api/internal/interfaces/http/router"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	// Initialize dependencies
	repo := persistence.NewMemoryTaskRepository()
	taskService := service.NewTaskService(repo)
	taskHandler := handler.NewTaskHandler(taskService)
	appRouter := router.NewRouter(taskHandler)

	// Start server
	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting Task Management API server on %s", addr)
	log.Printf("Health check available at http://localhost%s/health", addr)
	log.Printf("API endpoints available at http://localhost%s/tasks", addr)

	if err := http.ListenAndServe(addr, appRouter); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
