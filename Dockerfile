# Build stage
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application (pure Go, no CGO needed)
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o bin/peso ./cmd

# Final stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata wget

WORKDIR /app

# The executable includes migrations, templates and static assets.
COPY --from=builder /app/bin/peso .

# Create volume for database
RUN mkdir -p /app/data

# Expose port
EXPOSE 8082

# Set environment variables
ENV PORT=8082
ENV DB_PATH=/app/data/peso.db
ENV TZ=Europe/Rome

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --quiet --tries=1 --spider "http://127.0.0.1:${PORT}/health" || exit 1

# Run the application
CMD ["/app/peso"]
