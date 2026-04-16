# Quick Start Guide

## Running the Application

### Option 1: Using Go Run
```bash
cd task-management-api
go run cmd/api/main.go
```

### Option 2: Using Make
```bash
cd task-management-api
make run
```

### Option 3: Build and Run Binary
```bash
cd task-management-api
make build
./task-api
```

The server will start on `http://localhost:8080`

## Testing the API

### 1. Health Check
```bash
curl http://localhost:8080/health
```

### 2. Create a Task
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Complete project documentation",
    "description": "Write comprehensive README and guides",
    "status": "PENDING",
    "due_date": "2026-04-20"
  }'
```

### 3. Get All Tasks
```bash
curl http://localhost:8080/tasks
```

### 4. Get a Specific Task
```bash
# Replace {task-id} with actual task ID from create response
curl http://localhost:8080/tasks/{task-id}
```

### 5. Update a Task
```bash
# Replace {task-id} with actual task ID
curl -X PUT http://localhost:8080/tasks/{task-id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated title",
    "status": "IN_PROGRESS"
  }'
```

### 6. Delete a Task
```bash
# Replace {task-id} with actual task ID
curl -X DELETE http://localhost:8080/tasks/{task-id}
```

### 7. Filter Tasks by Status
```bash
curl http://localhost:8080/tasks?status=PENDING
```

### 8. Paginate Tasks
```bash
curl "http://localhost:8080/tasks?page=0&page_size=10"
```

### 9. Combine Filters
```bash
curl "http://localhost:8080/tasks?status=IN_PROGRESS&page=0&page_size=5"
```

## Running Tests

### Run All Tests
```bash
cd task-management-api
go test ./...
```

### Run Tests with Verbose Output
```bash
go test ./... -v
```

### Run Tests with Coverage
```bash
go test ./... -cover
```

### Generate Coverage Report
```bash
make test-coverage
# Opens coverage.html in browser
```

## Example Workflow

```bash
# 1. Start the server
go run cmd/api/main.go

# 2. In another terminal, create a task
TASK_ID=$(curl -s -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go",
    "description": "Study Go programming language",
    "status": "PENDING",
    "due_date": "2026-04-30"
  }' | jq -r '.id')

echo "Created task with ID: $TASK_ID"

# 3. Get the task
curl http://localhost:8080/tasks/$TASK_ID | jq

# 4. Update the task
curl -X PUT http://localhost:8080/tasks/$TASK_ID \
  -H "Content-Type: application/json" \
  -d '{
    "status": "IN_PROGRESS"
  }' | jq

# 5. List all tasks
curl http://localhost:8080/tasks | jq

# 6. Delete the task
curl -X DELETE http://localhost:8080/tasks/$TASK_ID
```

## Environment Variables

- `PORT`: Server port (default: 8080)

Example:
```bash
PORT=3000 go run cmd/api/main.go
```

## Troubleshooting

### Port Already in Use
If port 8080 is already in use, set a different port:
```bash
PORT=3000 go run cmd/api/main.go
```

### Tests Failing
Ensure all dependencies are installed:
```bash
go mod download
go mod tidy
```

### Build Issues
Clean and rebuild:
```bash
make clean
make build