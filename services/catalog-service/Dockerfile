# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the api directory
COPY api ./api

# Copy the catalog-service code
COPY services/catalog-service ./services/catalog-service

# Build the application
RUN cd services/catalog-service && go build -o main ./cmd

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/services/catalog-service/main .

# Copy the .env file # NOTE: Comentado para docker-compose.dev.yml (ya vienen cargadas las variables de entorno)
# COPY --from=builder /app/services/catalog-service/.env ./.env

# Expose port
EXPOSE 50051

# Run the application
CMD ["./main"]
