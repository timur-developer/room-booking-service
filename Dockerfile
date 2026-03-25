FROM golang:1.22-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY docs ./docs
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/service ./cmd/service

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /out/service /usr/local/bin/service

EXPOSE 8080

CMD ["/usr/local/bin/service"]
