FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN go build -o /bin/transaction-routine ./cmd/api

FROM alpine:3.21

WORKDIR /app

COPY --from=builder /bin/transaction-routine /usr/local/bin/transaction-routine

EXPOSE 8080

CMD ["transaction-routine"]
