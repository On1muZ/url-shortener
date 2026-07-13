FROM golang:1.26.4-alpine AS builder

WORKDIR /app
COPY go.sum go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/app ./cmd/shortener

FROM alpine:3.20

RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/bin/app .
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080
CMD ["./app"]
