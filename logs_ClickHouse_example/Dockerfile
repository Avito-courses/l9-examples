FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o pizzeria ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

RUN mkdir -p /var/log/pizzeria && chmod 777 /var/log/pizzeria

COPY --from=builder /app/pizzeria .

EXPOSE 8080

CMD ["./pizzeria"]
