FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o /load-test ./cmd/load-test

FROM alpine:3.21
COPY --from=builder /load-test /load-test
ENTRYPOINT ["/load-test"]