# Build stage
FROM golang:1.25.4-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o loginapp ./src/loginapp/main.go

# Run stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /build/loginapp .
COPY --from=builder /build/templates ./templates

EXPOSE 8080

CMD ["./loginapp"]