# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY main.go .

# Initialize module and let Go resolve imports directly from main.go
RUN go mod init crud-backend && go mod tidy

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Final lightweight stage
FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/main .

EXPOSE 5000

CMD ["./main"]

