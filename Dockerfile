# ---- Stage 1: Build Go binary ----
FROM golang:1.25-alpine AS go-builder
WORKDIR /build

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /build/muse-studio ./cmd/server

# ---- Stage 2: Build React ----
FROM node:22-alpine AS web-builder
WORKDIR /build

COPY web/package*.json ./
RUN npm ci

COPY web/ ./
RUN npm run build

# ---- Stage 3: Runtime ----
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget
WORKDIR /app

COPY --from=go-builder /build/muse-studio ./muse-studio
COPY --from=web-builder /build/dist ./web/dist

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/api/health || exit 1

ENTRYPOINT ["./muse-studio"]
