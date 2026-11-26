FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/bot ./cmd/bot

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /out/bot .
COPY config ./config

CMD ["./bot"]
