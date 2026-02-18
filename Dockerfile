# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o app .

# Run stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/app .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/uploads ./uploads
COPY --from=builder /app/.env .env

EXPOSE 8080

CMD ["./app"]
