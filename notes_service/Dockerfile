FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o notes-service cmd/notes-service/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/notes-service .
CMD ["./notes-service"]