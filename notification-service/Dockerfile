FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go mod files and download dependencies
COPY go.mod ./
COPY go.sum* ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o notification-service .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/notification-service .
COPY --from=builder /app/.env.example .env

EXPOSE 8085

CMD ["./notification-service"]
