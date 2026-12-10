FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/sys-fin-api ./cmd/web

FROM alpine:3.20
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /bin/sys-fin-api /usr/local/bin/sys-fin-api

EXPOSE 8080
CMD ["/usr/local/bin/sys-fin-api"]
