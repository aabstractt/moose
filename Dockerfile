# syntax=docker/dockerfile:1.4
# Build stage: compile the Go application
FROM golang:1.24-alpine AS builder

# Set working directory inside container
WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy dependency files first for better caching
COPY go.mod go.sum ./

# Mount GitHub token as a secret during build time
RUN --mount=type=secret,id=github_token \
    git config --global url."https://$(cat /run/secrets/github_token):x-oauth-basic@github.com/".insteadOf "https://github.com/" && \
    go mod download

# Copy source code
COPY . .

# Build the application with optimizations
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o moose-server .
# Set proper permissions
RUN chmod +x moose-server

# Final stage: using Alpine for better troubleshooting capabilities
FROM alpine:latest

# Install minimal dependencies
RUN apk --no-cache add ca-certificates tzdata

# Create app directory
WORKDIR /app

# Copy the binary from builder stage and ensure permissions are maintained
COPY --from=builder --chmod=755 /app/moose-server .

# Create non-root user
RUN adduser -D -h /app appuser
RUN chown appuser:appuser /app/moose-server
USER appuser

# Expose the necessary ports
EXPOSE 19132/udp

# Command to run when container starts
ENTRYPOINT ["/app/moose-server"]