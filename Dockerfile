FROM golang:1.26 AS builder

WORKDIR /app

RUN go install github.com/pressly/goose/v3/cmd/goose@v3.27.1

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o org-svc ./cmd/app

FROM debian:stable-slim

WORKDIR /app

COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/org-svc .

EXPOSE 8080

CMD ["./org-svc"]
