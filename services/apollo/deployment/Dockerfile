FROM golang:1.24.4-alpine AS builder

# Set the Current Working Directory inside the container
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Copy the source code into the container
COPY . .

# Build the Go app
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o main services/apollo/main.go

# Start a new stage from a minimal base image (Alpine)
FROM alpine:3.22

# Install libc6 compatibility (for Alpine)
RUN apk add --no-cache libc6-compat

WORKDIR /app

# Copy the compiled binary and required files
COPY --from=builder /app/main .

# Copy template and static files
COPY --from=builder /app/services/apollo/internal/templates ./services/apollo/internal/templates
COPY --from=builder /app/services/apollo/internal/static ./services/apollo/internal/static

# Run the executable
RUN chmod +x /app/main

CMD ["./main"]