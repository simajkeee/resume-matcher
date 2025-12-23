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
# We build from the cmd/server package
# -gcflags="all=-N -l" disables optimizations for debugging (Global for this dev container)
RUN CGO_ENABLED=0 GOOS=linux go build -gcflags="all=-N -l" -o resume-matcher ./cmd/server

# Install Delve with retry/fallback to direct proxy
RUN go install github.com/go-delve/delve/cmd/dlv@latest || (go env -w GOPROXY=direct && go install github.com/go-delve/delve/cmd/dlv@latest)

# Run stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for HTTPS requests to Gemini API
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/resume-matcher .
COPY --from=builder /go/bin/dlv /usr/local/bin/dlv

# Expose port
EXPOSE 8080 4000

# Run application directly by default (Fast start)
CMD ["./resume-matcher"]
