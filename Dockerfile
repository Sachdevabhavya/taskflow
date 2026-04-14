# Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy the go.mod and download dependencies first (caching optimization)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the Go application statically
RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./backend/cmd/api

# Final Stage (Tiny image)
FROM alpine:latest

WORKDIR /

# Copy only the compiled binary from the builder stage
COPY --from=builder /api /api
# Copy the .env file so the container has credentials
COPY .env .env

# Expose the API port
EXPOSE 4000

# Run the binary
CMD ["/api"]