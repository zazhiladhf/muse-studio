# Muse Studio

Aplikasi all-in-one untuk mengelola banyak akun Muse AI dan memproduksi konten affiliate.

## Fitur (v1)

- Kelola 15+ akun Muse dalam satu aplikasi
- Pantau sisa token semua akun secara otomatis (parallel polling)
- Switch akun sekali tap, tanpa re-login
- Proxy per akun + health check
- Prompt library (25 built-in + custom)
- Generate gambar/video dan lihat hasilnya di app
- PWA — installable di HP

## Arsitektur

```
Cloudflare Tunnel
        │
        ▼
   Go App :8080  ←── basic auth + React build + API + WebSocket
        │
   ┌────┴────┐
   ▼         ▼
 SQLite    File Store
 (volume)  (volume)
```

- **Backend**: Go + chi + SQLite + WebSocket
- **Frontend**: React + Vite + Tailwind (PWA)
- **Deploy**: Docker + Cloudflare Tunnel
- **Auth**: Basic auth (bcrypt)

## Live

**https://studio.zazhil.my.id**

## Mulai Cepat

### Local dev

```bash
cp .env.example .env
# isi MUSE_ENCRYPTION_KEY

make run      # backend
make seed     # import prompt
cd web && npm install && npm run dev
```

### Docker (VPS)

```bash
make docker-build
make docker-up
make docker-logs
```

### Deploy

```bash
# Push ke GitHub
git push

# Di VPS
cd ~/muse-studio
bash deploy/rebuild-app.sh
```

Lihat `DEPLOY.md` untuk detail lengkap.

## Struktur

```
cmd/server/       Entry point + static serving + SPA fallback
cmd/seed/         Import prompt built-in
internal/
  account/        CRUD + encrypt + parallel quota poller
  api/            chi router + handlers + basic auth + WebSocket
  db/             SQLite + migrations
  muse/           HTTP client Muse API
web/              React + Vite + Tailwind (PWA)
deploy/           Scripts VPS
data/             Runtime (di volume)
seed/             Prompt built-in
```

## VPS

| Item | Nilai |
|---|---|
| Host | `192.168.8.119` (user: `root`) |
| Arch | `aarch64` |
| RAM | 1.8GB + 2GB swap |
| Tunnel | Cloudflare → `localhost:8080` |
| Domain | `studio.zazhil.my.id` |
| Auth | `zazhil` / `muse2026` |
