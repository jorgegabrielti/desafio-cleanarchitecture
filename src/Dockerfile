# Stage 1: Build the Go binary
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o orderSystem ./cmd/orderSystem/

# Stage 2: Run the binary in a lightweight image
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/orderSystem .
COPY --from=builder /app/cmd/orderSystem/.env .
COPY --from=builder /app/sql/migrations ./sql/migrations
EXPOSE 8000 50051 8080
CMD ["./orderSystem"]
