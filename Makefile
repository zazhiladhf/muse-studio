.PHONY: run build seed tidy docker-build docker-up docker-down docker-logs docker-exec

# --- Local dev ---

# Jalankan backend
run:
	go run ./cmd/server

# Build binary
build:
	go build -o bin/muse-studio.exe ./cmd/server

# Import prompt built-in
seed:
	go run ./cmd/seed

# Tidy dependencies
tidy:
	go mod tidy

# --- Docker ---

# Build image
docker-build:
	docker compose build

# Jalankan semua service
docker-up:
	docker compose up -d

# Hentikan
docker-down:
	docker compose down

# Logs
docker-logs:
	docker compose logs -f

# Shell ke container app
docker-exec:
	docker compose exec app sh

# Cek data persisten
docker-check:
	docker compose exec app ls -la /data
