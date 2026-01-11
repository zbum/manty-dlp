# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies (Tesseract + Leptonica)
RUN apk add --no-cache \
    git \
    gcc \
    g++ \
    musl-dev \
    tesseract-ocr-dev \
    leptonica-dev

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary with OCR support
RUN CGO_ENABLED=1 GOOS=linux go build -tags ocr -ldflags="-w -s" -o manty-dlp .

# Runtime stage
FROM alpine:3.20

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    tesseract-ocr \
    tesseract-ocr-data-eng \
    tesseract-ocr-data-kor

# Copy binary from builder
COPY --from=builder /app/manty-dlp .

# Copy migrations if needed
COPY --from=builder /app/migrations ./migrations

# Expose port
EXPOSE 8080

# Run
ENTRYPOINT ["./manty-dlp"]