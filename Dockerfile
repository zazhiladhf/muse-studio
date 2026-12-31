# ---- Stage 1: Build Go binary ----
FROM golang:1.25-alpine AS go-builder
WORKDIR /build

# Go proxy kadang lambat dari VPS ini — retry + timeout panjang.
ENV GOMAXPROCS=1 \
    GOFLAGS=-mod=mod \
    GOPROXY=https://proxy.golang.org,direct

# Copy source dulu — go mod tidy butuh source untuk resolve import
COPY . .

# cmd/seed pakai //go:embed prompts.json, tapi file ada di seed/.
# Copy ke cmd/seed/ supaya embed menemukan.
RUN cp seed/prompts.json cmd/seed/prompts.json

# `go mod tidy` membaca import di source, lebih akurat dari `go mod download`.
# Retry 3x karena TLS handshake timeout sering terjadi di koneksi lambat.
RUN for i in 1 2 3; do \
      go mod tidy && break || \
      { echo "tidy attempt $i failed, retrying..."; sleep 5; }; \
    done && \
    CGO_ENABLED=0 go build -ldflags="-s -w" -o /build/muse-studio ./cmd/server && \
    CGO_ENABLED=0 go build -ldflags="-s -w" -o /build/muse-seed ./cmd/seed

# ---- Stage 2: Build React ----
FROM node:22-alpine AS web-builder
WORKDIR /build

COPY web/package.json ./
# `npm install` generate package-lock.json di dalam image.
# `npm ci` butuh lockfile yang sudah ada — belum ada di repo.
RUN npm install --no-audit --no-fund

COPY web/ ./
RUN npm run build

# ---- Stage 3: Runtime ----
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget
WORKDIR /app

COPY --from=go-builder /build/muse-studio ./muse-studio
# Seed command ikut ke image — prompt di-embed ke binary (//go:embed),
# jadi seed/prompts.json tidak perlu ikut.
COPY --from=go-builder /build/muse-seed ./muse-seed
COPY --from=web-builder /build/dist ./web/dist

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://localhost:8080/api/health || exit 1

ENTRYPOINT ["./muse-studio"]
