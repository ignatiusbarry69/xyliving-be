FROM golang:1.23 AS builder
WORKDIR /app
COPY . .
WORKDIR /app/services/trip-service
RUN CGO_ENABLED=0 GOOS=linux go build -o trip-service ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates curl
WORKDIR /root/
COPY --from=builder /app/services/trip-service/trip-service .
RUN curl -L https://github.com/pressly/goose/releases/download/v3.21.1/goose_linux_x86_64 -o /usr/local/bin/goose && chmod +x /usr/local/bin/goose
CMD ["./trip-service"] 
