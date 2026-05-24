FROM golang:1.26 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o org-svc ./cmd/app

FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/org-svc .

EXPOSE 8080

CMD ["./org-svc"]
