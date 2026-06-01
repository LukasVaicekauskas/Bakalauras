# Build
FROM golang:1.24-alpine AS builder
WORKDIR /src

ENV GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

# Run
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget

WORKDIR /app
COPY --from=builder /server /app/server

ENV ADDR=:8080
EXPOSE 8080

CMD ["/app/server"]
