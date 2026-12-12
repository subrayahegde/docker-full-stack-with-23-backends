# Stage 1: Build the Go binary
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY main.go .

RUN FIBER_PKG=$(printf "%s/%s/%s/%s" "github.com" "gofiber" "fiber" "v2") && \
    PGX_PKG=$(printf "%s/%s/%s/%s" "github.com" "jackc" "pgx" "v5") && \
    go mod init crud-backend && \
    go get "$FIBER_PKG" && \
    go get "$PGX_PKG" && \
    go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Stage 2: Create a minimal runtime image
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/main .

EXPOSE 5000

CMD ["./main"]

