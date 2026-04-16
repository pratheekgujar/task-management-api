# ---------- Build Stage ----------
FROM golang:1.25-alpine AS builder

# Install git (required for private/public modules sometimes)
RUN apk add --no-cache git

# Set working directory
WORKDIR /app

# Copy go mod files first (for caching dependencies)
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary (static build)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o task-api cmd/api/main.go


# ---------- Runtime Stage ----------
FROM alpine:3.20

# Install CA certificates (required for HTTPS calls)
RUN apk --no-cache add ca-certificates

# Create non-root user (security best practice)
RUN adduser -D appuser

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/task-api .

# Change ownership to non-root user
RUN chown appuser:appuser task-api

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Environment variable
ENV PORT=8080

# Run the binary
CMD ["./task-api"]