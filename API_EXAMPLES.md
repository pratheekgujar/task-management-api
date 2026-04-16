# API Usage Examples

This document provides practical examples for testing the Task Management API.

## Prerequisites

The API server should be running on `http://localhost:8080`

```bash
# Start the server
go run cmd/api/main.go

# Or using Docker
docker-compose up -d
```

## Testing with curl

### 1. Health Check
```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{"status":"healthy"}
```

---

### 2. Create a Task

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project documentation",
    "description": "Write comprehensive README and API docs",
    "status": "PENDING",
    "due_date": "2026-04-20"
  }'
```

**Expected Response (201 Created):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Complete project documentation",
  "description": "Write comprehensive README and API docs",
  "status": "PENDING",
  "due_date": "2026-04-20",
  "created_at": "2026-04-14T18:00:00Z",
  "updated_at": "2026-04-14T18:00:00Z"
}
```

---

### 3. Get All Tasks

```bash
curl http://localhost:8080/tasks
```

**Expected Response (200 OK):**
```json
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Complete project documentation",
    "description": "Write comprehensive README and API docs",
    "status": "PENDING",
    "due_date": "2026-04-20",
    "created_at": "2026-04-14T18:00:00Z",
    "updated_at": "2026-04-14T18:00:00Z"
  }
]
```

---

### 4. Get a Specific Task

```bash
# Replace {task-id} with actual task ID
curl http://localhost:8080/tasks/550e8400-e29b-41d4-a716-446655440000
```

**Expected Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Complete project documentation",
  "description": "Write comprehensive README and API docs",
  "status": "PENDING",
  "due_date": "2026-04-20",
  "created_at": "2026-04-14T18:00:00Z",
  "updated_at": "2026-04-14T18:00:00Z"
}
```

---

### 5. Update a Task

```bash
# Replace {task-id} with actual task ID
curl -X PUT http://localhost:8080/tasks/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated: Complete project documentation",
    "status": "IN_PROGRESS"
  }'
```

**Expected Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Updated: Complete project documentation",
  "description": "Write comprehensive README and API docs",
  "status": "IN_PROGRESS",
  "due_date": "2026-04-20",
  "created_at": "2026-04-14T18:00:00Z",
  "updated_at": "2026-04-14T18:05:00Z"
}
```

---

### 6. Delete a Task

```bash
# Replace {task-id} with actual task ID
curl -X DELETE http://localhost:8080/tasks/550e8400-e29b-41d4-a716-446655440000
```

**Expected Response (204 No Content):**
No response body

---

### 7. Filter Tasks by Status

```bash
# Get all PENDING tasks
curl http://localhost:8080/tasks?status=PENDING

# Get all IN_PROGRESS tasks
curl http://localhost:8080/tasks?status=IN_PROGRESS

# Get all DONE tasks
curl http://localhost:8080/tasks?status=DONE
```

---

### 8. Paginate Tasks

```bash
# Get first page (10 items per page)
curl "http://localhost:8080/tasks?page=0&page_size=10"

# Get second page
curl "http://localhost:8080/tasks?page=1&page_size=10"

# Get first 5 items
curl "http://localhost:8080/tasks?page=0&page_size=5"
```

---

### 9. Combine Filters

```bash
# Get PENDING tasks with pagination
curl "http://localhost:8080/tasks?status=PENDING&page=0&page_size=5"

# Get IN_PROGRESS tasks, second page
curl "http://localhost:8080/tasks?status=IN_PROGRESS&page=1&page_size=10"
```

---

## Complete Workflow Example

```bash
#!/bin/bash

# 1. Create multiple tasks
echo "Creating tasks..."

TASK1=$(curl -s -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Design database schema",
    "description": "Create ER diagram and table definitions",
    "status": "PENDING",
    "due_date": "2026-04-16"
  }' | jq -r '.id')

TASK2=$(curl -s -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Implement API endpoints",
    "description": "Build REST API with Go",
    "status": "IN_PROGRESS",
    "due_date": "2026-04-18"
  }' | jq -r '.id')

TASK3=$(curl -s -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Write unit tests",
    "description": "Achieve 100% test coverage",
    "status": "PENDING",
    "due_date": "2026-04-20"
  }' | jq -r '.id')

echo "Created tasks: $TASK1, $TASK2, $TASK3"

# 2. List all tasks
echo -e "\n\nAll tasks:"
curl -s http://localhost:8080/tasks | jq

# 3. Filter by status
echo -e "\n\nPENDING tasks:"
curl -s "http://localhost:8080/tasks?status=PENDING" | jq

# 4. Update a task
echo -e "\n\nUpdating task $TASK1..."
curl -s -X PUT http://localhost:8080/tasks/$TASK1 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "IN_PROGRESS"
  }' | jq

# 5. Get updated task
echo -e "\n\nUpdated task:"
curl -s http://localhost:8080/tasks/$TASK1 | jq

# 6. Delete a task
echo -e "\n\nDeleting task $TASK3..."
curl -s -X DELETE http://localhost:8080/tasks/$TASK3

# 7. Verify deletion
echo -e "\n\nRemaining tasks:"
curl -s http://localhost:8080/tasks | jq
```

---

## Error Responses

### 400 Bad Request - Missing Required Field
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Missing title field"
  }'
```

**Response:**
```json
{
  "error": "Failed to create task",
  "message": "title is required"
}
```

### 400 Bad Request - Invalid Date Format
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Task",
    "due_date": "invalid-date"
  }'
```

**Response:**
```json
{
  "error": "Invalid due_date format",
  "message": "Expected format: YYYY-MM-DD"
}
```

### 400 Bad Request - Past Due Date
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Task",
    "due_date": "2020-01-01"
  }'
```

**Response:**
```json
{
  "error": "Failed to create task",
  "message": "due_date must be in the future"
}
```

### 404 Not Found - Task Does Not Exist
```bash
curl http://localhost:8080/tasks/non-existing-id
```

**Response:**
```json
{
  "error": "Task not found"
}
```

---

## Testing with HTTPie

If you prefer HTTPie over curl:

```bash
# Install HTTPie
brew install httpie  # macOS
# or
pip install httpie   # Python

# Create task
http POST localhost:8080/tasks \
  title="Test Task" \
  description="Test Description" \
  status="PENDING" \
  due_date="2026-04-20"

# Get all tasks
http GET localhost:8080/tasks

# Update task
http PUT localhost:8080/tasks/{task-id} \
  status="IN_PROGRESS"

# Delete task
http DELETE localhost:8080/tasks/{task-id}
```

---

## Testing with Postman

1. Import the following collection or create requests manually
2. Set base URL: `http://localhost:8080`
3. Create requests for each endpoint
4. Use environment variables for task IDs

### Postman Collection Structure
```
Task Management API
├── Health Check (GET /health)
├── Create Task (POST /tasks)
├── Get All Tasks (GET /tasks)
├── Get Task (GET /tasks/:id)
├── Update Task (PUT /tasks/:id)
├── Delete Task (DELETE /tasks/:id)
├── Filter by Status (GET /tasks?status=PENDING)
└── Paginate (GET /tasks?page=0&page_size=10)
```

---

## Notes

- All timestamps are in UTC
- Task IDs are UUIDs generated automatically
- Due dates must be in YYYY-MM-DD format
- Due dates must be in the future
- Status values: PENDING, IN_PROGRESS, DONE
- Default status is PENDING if not specified
- Tasks are always sorted by due_date (ascending)