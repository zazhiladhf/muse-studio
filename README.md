# Muse Studio

Aplikasi all-in-one untuk mengelola banyak akun Muse AI dan memproduksi konten affiliate.

## Fitur (v1)

- Kelola 15+ akun Muse dalam satu aplikasi
- Pantau sisa token semua akun secara otomatis (parallel polling)
- Switch akun sekali tap, tanpa re-login
- Proxy per akun + health check
- Prompt library (built-in + custom)
- Generate gambar/video dan lihat hasilnya di app

## Arsitektur

- **Backend**: Go + chi + SQLite + WebSocket
- **Frontend**: React + Vite (PWA, installable di HP)
- **Deploy**: Docker + docker-compose + Caddy

Lihat `BLUEPRINT.md` untuk detail lengkap.

## Mulai Cepat

### Local dev

```bash
# Setup
cp .env.example .env
# isi MUSE_ENCRYPTION_KEY

# Jalankan backend
make run

# Import prompt built-in
make seed
```

### Docker

```bash
# Build
make docker-build

# Jalankan
make docker-up

# Logs
make docker-logs

# Cek data persisten
make docker-check
```

## Struktur

```
cmd/server/       Entry point
internal/         Business logic
web/              Frontend (React + Vite)
deploy/           Caddyfile
.github/          GitHub Actions deploy
data/             Runtime (db, files, backups) — DI VOLUME
seed/             Prompt built-in
```

## Deploy

Lihat `DEPLOY.md`.

**VPS:** Armbian (aarch64) · Docker 29 · 1.8GB RAM
**Domain:** zazhil.my.id
**Akses:** port 8443 (Nginx BT Panel di port 80)
**CI/CD:** GitHub Actions → build linux/arm64 → GHCR → deploy
