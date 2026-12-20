# --- Stage 1: Builder ---
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o document-server ./cmd/server

# --- Stage 2: Runner ---
FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/document-server .
COPY --from=builder /app/migrations ./migrations

RUN chmod +x /app/document-server && \
    mkdir -p /app/uploads && chmod 755 /app/uploads

EXPOSE 8080