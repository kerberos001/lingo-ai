# --- Stage 1: Build Stage ---
FROM golang:1.24.3-alpine AS builder

RUN apk --no-cache add ca-certificates && update-ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -o text-verify ./cmd/service/main.go

# --- Stage 2: Runtime Stage ---
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/text-verify .

ENV RABBITMQ_URL="amqp://guest:guest@lingo-rabbitmq:5672/"
CMD ["./text-verify"]
