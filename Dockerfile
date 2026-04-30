FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-linkmode external -extldflags '-static'" -o gdns .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/gdns .
COPY gdns.db .

EXPOSE 8053/udp

ENTRYPOINT ["/app/gdns"]
