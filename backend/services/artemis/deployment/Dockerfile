ARG APP_VERSION
FROM golang:1.26.2-alpine AS builder

WORKDIR /app

COPY backend/go.mod backend/go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

COPY backend/ .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main services/artemis/main.go

FROM alpine:3.21

ARG APP_VERSION
ENV APP_VERSION=${APP_VERSION}

COPY --from=builder /app/main /main

CMD ["/main"]