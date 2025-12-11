# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Production stage
FROM alpine:latest AS production

RUN apk --no-cache add ca-certificates postgresql-client

WORKDIR /root/gresql-client

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/main .
COPY --from=builder /app/migrations ./migrations
COPY docker/migrate.sh ./migrate.sh

RUN chmod +x ./migrate.sh

EXPOSE 8080

CMD ["./main"]
