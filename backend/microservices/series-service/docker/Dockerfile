# Series Service Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy shared module first (including go.mod and go.sum)
COPY shared ./shared

# Copy service files
COPY microservices/series-service/go.mod microservices/series-service/go.sum ./

# Fix the replace directive
RUN go mod edit -replace shared=./shared

# Copy the rest of the service files
COPY microservices/series-service/api ./api

# Download dependencies (this will use the shared module's go.sum for shared deps)
RUN go mod download
RUN go mod tidy

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./api/cmd

# Production stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder stage
COPY --from=builder /app/main .

# Expose port
EXPOSE 3002

# Run the binary
CMD ["./main"]
