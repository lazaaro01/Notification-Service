FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o notification-service ./cmd/api


FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/notification-service .

EXPOSE 8080

CMD ["./notification-service"]