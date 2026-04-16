# Task Management API

A RESTful API for managing tasks, built with Go using Domain-Driven Design (DDD) principles and Test-Driven Development (TDD).

## Features

- ✅ Create, Read, Update, and Delete tasks
- ✅ Task validation (title and due date required)
- ✅ Task status management (PENDING, IN_PROGRESS, DONE)
- ✅ Filter tasks by status
- ✅ Pagination support
- ✅ Tasks sorted by due date
- ✅ Future date validation for due dates
- ✅ In-memory storage
- ✅ Comprehensive test coverage (unit and integration tests)
- ✅ Clean architecture with DDD principles

## Project Structure

```
task-management-api/
├── cmd/
│   └── api/
│       ├── main.go              # Application entry point
│       └── main_test.go         # Integration tests
├── internal/
│   ├── domain/
│   │   ├── model/
│   │   │   ├── task.go          # Task entity with validation
│   │   │   └── task_test.go     # Task model tests
│   │   ├── repository/
│   │   │   └── task_repository.go  # Repository interface
│   │   └── service/
│   │       ├── task_service.go     # Business logic
│   │       └── task_service_test.go # Service tests
│   ├── infrastructure/
│   │   └── persistence/
│   │       ├── memory_task_repository.go      # In-memory implementation
│   │       └── memory_task_repository_test.go # Repository tests
│   └── interfaces/
│       └── http/
│           ├── dto/
│           │   └── task_dto.go     # Data transfer objects
│           ├── handler/
│           │   ├── task_handler.go      # HTTP handlers
│           │   └── task_handler_test.go # Handler tests
│           └── router/
│               └── router.go       # HTTP routing
├── go.mod
├── go.sum
└── README.md
```

## Architecture

The project follows **Domain-Driven Design (DDD)** principles with clear separation of concerns:

### Layers

1. **Domain Layer** (`internal/domain/`)
   - **Models**: Core business entities (Task) with validation logic
   - **Repository Interfaces**: Contracts for data persistence
   - **Services**: Business logic and use cases

2. **Infrastructure Layer** (`internal/infrastructure/`)
   - **Persistence**: Concrete implementations of repositories (in-memory storage)

3. **Interface Layer** (`internal/interfaces/`)
   - **HTTP Handlers**: Request/response handling
   - **DTOs**: Data transfer objects for API communication
   - **Router**: HTTP routing configuration

4. **Application Layer** (`cmd/api/`)
   - **Main**: Application bootstrap and dependency injection

## API Endpoints

### Create Task
```http
POST /tasks
Content-Type: application/json

{
  "title": "Complete project documentation",
  "description": "Write comprehensive README",
  "status": "PENDING",
  "due_date": "2026-04-20"
}

Response: 201 Created
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Complete project documentation",
  "description": "Write comprehensive README",
  "status": "PENDING",
  "due_date": "2026-04-20",
  "created_at": "2026-04-14T18:00:00Z",
  "updated_at": "2026-04-14T18:00:00Z"
}
```

### Get Task
```http
GET /tasks/{id}

Response: 200 OK
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Complete project documentation",
  "description": "Write comprehensive README",
  "status": "PENDING",
  "due_date": "2026-04-20",
  "created_at": "2026-04-14T18:00:00Z",
  "updated_at": "2026-04-14T18:00:00Z"
}

Response: 404 Not Found (if task doesn't exist)
{
  "error": "Task not found"
}
```

### List All Tasks
```http
GET /tasks

Response: 200 OK
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Task 1",
    "status": "PENDING",
    "due_date": "2026-04-15",
    ...
  },
  {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "title": "Task 2",
    "status": "IN_PROGRESS",
    "due_date": "2026-04-16",
    ...
  }
]
```

### Filter by Status
```http
GET /tasks?status=PENDING

Response: 200 OK
[
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Task 1",
    "status": "PENDING",
    ...
  }
]
```

### Pagination
```http
GET /tasks?page=0&page_size=10

Response: 200 OK
[
  // First 10 tasks sorted by due_date
]
```

### Update Task
```http
PUT /tasks/{id}
Content-Type: application/json

{
  "title": "Updated title",
  "status": "IN_PROGRESS"
}

Response: 200 OK
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Updated title",
  "status": "IN_PROGRESS",
  ...
}

Response: 404 Not Found (if task doesn't exist)
{
  "error": "Task not found"
}
```

### Delete Task
```http
DELETE /tasks/{id}

Response: 204 No Content

Response: 404 Not Found (if task doesn't exist)
{
  "error": "Task not found"
}
```

### Health Check
```http
GET /health

Response: 200 OK
{
  "status": "healthy"
}
```

## Task Model

### Fields
- `id` (string, auto-generated UUID)
- `title` (string, required, max 200 characters)
- `description` (string, optional)
- `status` (enum: PENDING, IN_PROGRESS, DONE, default: PENDING)
- `due_date` (date, required, must be in the future, format: YYYY-MM-DD)
- `created_at` (timestamp, auto-generated)
- `updated_at` (timestamp, auto-updated)

### Validation Rules
1. **Title**: Required, cannot be empty, max 200 characters
2. **Due Date**: Required, must be a valid date in the future
3. **Status**: Must be one of: PENDING, IN_PROGRESS, DONE

## Getting Started

### Prerequisites
- Go 1.21 or higher

### Installation

1. Clone the repository:
```bash
cd task-management-api
```

2. Install dependencies:
```bash
go mod download
```

### Running the Application

```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

To use a different port:
```bash
PORT=3000 go run cmd/api/main.go
```

### Running Tests

Run all tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test ./... -cover
```

Run tests with verbose output:
```bash
go test ./... -v
```

Run specific test package:
```bash
go test ./internal/domain/model -v
go test ./internal/domain/service -v
go test ./internal/infrastructure/persistence -v
go test ./internal/interfaces/http/handler -v
go test ./cmd/api -v
```

### Building the Application

```bash
go build -o task-api cmd/api/main.go
```

Run the built binary:
```bash
./task-api
```

## Testing Strategy

The project follows **Test-Driven Development (TDD)** with comprehensive test coverage:

### Unit Tests
- **Model Tests** (`internal/domain/model/task_test.go`): Test task entity validation and business rules
- **Service Tests** (`internal/domain/service/task_service_test.go`): Test business logic with mocked dependencies
- **Repository Tests** (`internal/infrastructure/persistence/memory_task_repository_test.go`): Test data persistence operations
- **Handler Tests** (`internal/interfaces/http/handler/task_handler_test.go`): Test HTTP request/response handling

### Integration Tests
- **API Tests** (`cmd/api/main_test.go`): End-to-end tests for all API endpoints

### Test Coverage
- Domain models: 100%
- Services: 100%
- Repositories: 100%
- HTTP handlers: 100%
- Integration tests: All endpoints covered

## Design Patterns

### Domain-Driven Design (DDD)
- **Entities**: Task with identity and lifecycle
- **Value Objects**: TaskStatus enum
- **Repositories**: Abstract data access
- **Services**: Business logic encapsulation
- **DTOs**: Separate domain models from API contracts

### SOLID Principles
- **Single Responsibility**: Each layer has a single, well-defined purpose
- **Open/Closed**: Extensible through interfaces
- **Liskov Substitution**: Repository interface allows different implementations
- **Interface Segregation**: Small, focused interfaces
- **Dependency Inversion**: Depend on abstractions, not concretions

### Clean Code Practices
- Meaningful variable and function names
- Small, focused functions
- Comprehensive error handling
- Consistent code formatting
- Extensive documentation

## Error Handling

The API returns appropriate HTTP status codes and error messages:

- `200 OK`: Successful GET/PUT request
- `201 Created`: Successful POST request
- `204 No Content`: Successful DELETE request
- `400 Bad Request`: Invalid request body or validation error
- `404 Not Found`: Resource not found
- `500 Internal Server Error`: Server error

Error response format:
```json
{
  "error": "Error type",
  "message": "Detailed error message"
}
```

## Bonus Features Implemented

✅ **Pagination**: Use `page` and `page_size` query parameters
```http
GET /tasks?page=0&page_size=10
```

✅ **Status Filtering**: Filter tasks by status
```http
GET /tasks?status=PENDING
```

✅ **Date Validation**: Due dates must be in the future
- Validates date format (YYYY-MM-DD)
- Ensures date is not in the past

✅ **Combined Filtering**: Use both pagination and filtering
```http
GET /tasks?status=IN_PROGRESS&page=0&page_size=5
```

## Future Enhancements

- [ ] Database persistence (PostgreSQL, MongoDB)
- [ ] Authentication and authorization
- [ ] Task assignment to users
- [ ] Task priorities
- [ ] Task tags/categories
- [ ] Search functionality
- [ ] Sorting options (by title, status, created_at)
- [ ] Task comments/notes
- [ ] Task history/audit log
- [ ] API rate limiting
- [ ] OpenAPI/Swagger documentation
- [ ] Docker containerization
- [ ] CI/CD pipeline

## Contributing

1. Follow the existing code structure and patterns
2. Write tests for all new features
3. Ensure all tests pass before submitting
4. Follow Go best practices and conventions
5. Update documentation as needed

## License

This project is created as a demonstration of DDD and TDD principles in Go.

## Author

Built with ❤️ using Go, following Domain-Driven Design and Test-Driven Development principles.
## Docker Support

### Using Docker

#### Build Docker Image
```bash
docker build -t task-management-api .
```

#### Run Docker Container
```bash
docker run -p 8080:8080 task-management-api
```

#### Run with Custom Port
```bash
docker run -p 3000:3000 -e PORT=3000 task-management-api
```

### Using Docker Compose

#### Start the Application
```bash
docker-compose up -d
```

#### View Logs
```bash
docker-compose logs -f
```

#### Stop the Application
```bash
docker-compose down
```

#### Rebuild and Start
```bash
docker-compose up -d --build
```
