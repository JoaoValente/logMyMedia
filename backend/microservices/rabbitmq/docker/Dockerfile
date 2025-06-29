# RabbitMQ Setup Service Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy service files
COPY microservices/rabbitmq/go.mod microservices/rabbitmq/go.sum ./
RUN go mod download

COPY microservices/rabbitmq/ .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd

# Production stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder stage
COPY --from=builder /app/main .

# Run the binary
CMD ["./main"]
