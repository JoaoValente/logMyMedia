# Gateway Service Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy shared module first
COPY shared ./shared

# Copy service files and use clean go.mod (no go.sum to avoid cached refs)
COPY microservices/gateway-service/go.mod.new ./go.mod

# Set up correct replace directive for Docker context
RUN go mod edit -replace shared=./shared

# Copy source files but exclude the problematic go.mod and go.sum
COPY microservices/gateway-service/api ./api

# Remove any existing go.sum and completely clean cache
RUN rm -f go.sum
RUN go clean -modcache
RUN go clean -cache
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
EXPOSE 3000

# Run the binary
CMD ["./main"]
