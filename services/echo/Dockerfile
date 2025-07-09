# ──────────────────────────────────────────────────────────────────────────────
# Stage 1 – build
# ──────────────────────────────────────────────────────────────────────────────
FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -ldflags="-s -w" -o echo-server .

# ──────────────────────────────────────────────────────────────────────────────
# Stage 2 – tiny runtime
# ──────────────────────────────────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /app/echo-server .

# PORT env is optional; defaults to 3001 (see main.go)
ENV PORT=3001
EXPOSE 3001

USER nonroot
ENTRYPOINT ["/app/echo-server"]