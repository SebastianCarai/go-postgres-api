FROM golang:1.27.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /api ./cmd

FROM alpine:3.23

RUN apk add --no-cache ca-certificates

COPY --from=builder /api /api

EXPOSE 8080

CMD ["/api"]