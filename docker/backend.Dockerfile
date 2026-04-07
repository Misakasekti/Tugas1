# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /backend-api cmd/api/main.go

# Run stage
FROM alpine:3.18
WORKDIR /app
COPY --from=builder /backend-api .
COPY .env .

EXPOSE 8080
CMD ["/app/backend-api"]
