# Stage 1: build
FROM golang:1.25.6-alpine AS builder

WORKDIR /app

# Copy go.mod/go.sum first for better layer caching.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code.
COPY . .

# Build a static binary (CGO disabled).
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o app .

# Stage 2: runtime
FROM alpine:3.19

# Certificates are commonly needed for outbound HTTPS calls.
RUN apk add --no-cache ca-certificates

# Create a non-root user.
RUN addgroup -S app && adduser -S -G app app

WORKDIR /home/app

# Copy the binary from the builder stage.
COPY --from=builder /app/app ./app

# Default port (can be overridden via env var at runtime).
ENV PORT=3000
EXPOSE 3000

USER app
CMD ["./app"]