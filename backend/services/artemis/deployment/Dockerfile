FROM golang:1.26.0-alpine AS builder

# Set the Current Working Directory inside the container
WORKDIR /app

# Copy go mod and sum files
COPY backend/go.mod backend/go.sum ./

# Download all dependencies
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Copy the source code into the container
COPY backend/ .

# Build the Go app
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o main services/artemis/main.go

# Start a new stage from a minimal base image (Alpine)
FROM alpine:3.23

# Install libc6 compatibility (for Alpine)
RUN apk add --no-cache libc6-compat

WORKDIR /app

# Copy the compiled binary and required files
COPY --from=builder /app/main .

# Run the executable
CMD ["./main"]