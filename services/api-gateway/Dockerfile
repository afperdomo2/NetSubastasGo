# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the api directory
COPY api ./api

# Copy the api-gateway service code
COPY services/api-gateway ./services/api-gateway

# Build the application
RUN cd services/api-gateway && go build -o main ./cmd

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/services/api-gateway/main .

# Copy the .env file # NOTE: Comentado para docker-compose.dev.yml (ya vienen cargadas las variables de entorno)
# COPY --from=builder /app/services/api-gateway/.env ./.env

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]
