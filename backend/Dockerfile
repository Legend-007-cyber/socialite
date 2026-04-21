# ── Stage 1: Build ──────────────────────────────────
FROM golang:1.22-alpine AS builder

# Install sqlite C lib (needed for CGO with mattn/go-sqlite3)
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=1 is required for sqlite3 driver
RUN CGO_ENABLED=1 GOOS=linux go build -o server ./server.go

# ── Stage 2: Run ────────────────────────────────────
FROM alpine:latest
RUN apk add --no-cache sqlite-libs ca-certificates

WORKDIR /app
COPY --from=builder /app/server .
# Copy migrations into the final image
COPY --from=builder /app/pkg/db/migrations ./pkg/db/migrations

EXPOSE 8080
CMD ["./server"]