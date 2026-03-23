# Step 1: Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy dependency files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build aplikasi dari folder cmd/iam
RUN go build -o main ./cmd/iam/main.go

# Step 2: Run stage (Lightweight image)
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/main .
COPY .env .

EXPOSE 8080
CMD ["./main"]
