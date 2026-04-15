FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o distgrep ./cmd/distgrep

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/distgrep .

ENTRYPOINT ["./distgrep"]
