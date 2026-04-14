FROM golang:1.26.0-alpine AS builder

WORKDIR /app

COPY backend/go.mod backend/go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY backend/ .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o main services/athena/main.go

FROM alpine:3.23

RUN apk add --no-cache libc6-compat

WORKDIR /app

COPY --from=builder /app/main .

CMD ["./main"]
