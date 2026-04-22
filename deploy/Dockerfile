FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/subscription-service ./cmd/app

FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /bin/subscription-service /app/subscription-service
COPY --from=builder /src/docs /app/docs
COPY --from=builder /src/migrations /app/migrations

EXPOSE 8080

CMD ["/app/subscription-service"]