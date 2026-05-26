# Production Go binary — final image is ~5MB using scratch
# Build: docker build -t myapp:latest -f Dockerfile.go .

# ── Stage 1: Build ──────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

# Install git (needed for go get with private repos)
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Download dependencies first (cache layer)
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source and build
COPY . .

# CGO_ENABLED=0: static binary (no C libs, works in scratch)
# -ldflags: strip debug info for smaller binary
# -trimpath: remove local paths from binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -extldflags '-static'" \
    -trimpath \
    -o /bin/server \
    ./cmd/server

# ── Stage 2: Production (scratch = empty, no OS) ────────────────────────────
FROM scratch

# Copy SSL certs (for HTTPS calls)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# Copy timezone data (for time.LoadLocation)
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy binary
COPY --from=builder /bin/server /server

EXPOSE 8080

ENTRYPOINT ["/server"]
# Result: ~5-10MB image with zero attack surface
