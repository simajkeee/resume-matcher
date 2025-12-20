# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
# We build all files in the current package
RUN CGO_ENABLED=0 GOOS=linux go build -o resume-matcher .

# Run stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for HTTPS requests to Gemini API
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/resume-matcher .

# Copy templates
COPY templates ./templates

# Expose port
EXPOSE 8080

# Run the application
CMD ["./resume-matcher"]
