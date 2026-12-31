# Muse Studio — Blueprint

> Aplikasi all-in-one untuk mengelola banyak akun Muse AI dan memproduksi konten affiliate.
> Versi: v0.2 · 2026-12-31
>
> **v0.2:** Tauri + Expo dihapus. Jadi satu React SPA (PWA) + Go backend di VPS.

---

## 1. Ringkasan Produk

**Masalah:** Punya 15+ akun Muse AI untuk eksperimen, capek bolak-balik login, sering kehabisan ide, dan nggak tahu akun mana yang masih punya kuota.

**Solusi:** Satu aplikasi *control center* — semua akun dalam satu genggaman, token terpantau otomatis, prompt siap pakai, hasil konten terorganisir.

**Prinsip desain:**

1. **Akun adalah resource, bukan identitas.** App yang memilih akun berdasarkan kondisi, bukan kamu yang memilih manual. Fondasi untuk fitur batch nanti.
2. **Backend pintar, client bodoh.** Semua logic (token, kuota, proxy, routing) di Go backend. Desktop & mobile cuma tampilan + kontrol.
3. **Proaktif, bukan reaktif.** App tahu sebelum kuota habis, bukan setelah.
4. **Data bisa dibawa.** Export/import satu tap. 15+ akun + prompt custom = aset.

---

## 2. Arsitektur

```
+------------------------------------------------------+
|              REACT SPA  (PWA)                        |
|     satu codebase — desktop browser & HP             |
|     installable: Add to Home Screen                  |
+------------------------+-----------------------------+
                         |  REST API + WebSocket
                         |  (HTTPS, reverse proxy)
                         |
        +----------------v---------------+
        |         GO BACKEND  (VPS)      |
        |                                |
        |  +--------------------------+  |
        |  | Account Manager          |  |
        |  |  * token pool            |  |
        |  |  * quota poller          |  |   +--------------+
        |  |  * auto-select           |  |   |  File Store  |
        |  +------------+-------------+  |   |  gambar/     |
        |               |                |   |  video       |
        |  +------------v-------------+  |   +--------------+
        |  | Proxy Router             |  |
        |  |  * health check          |  |
        |  +------------+-------------+  |
        |               |                |
        |  +------------v-------------+  |
        |  | SQLite (DB)              |  |
        |  +--------------------------+  |
        +----------------+---------------+
                         |
              +----------v-----------+
              |      MUSE API        |
              |  per akun = per team |
              |  POST /muse-code/key |
              |  /v1/...             |
              +----------------------+
```

### Kenapa keputusan ini

| Keputusan | Alasan |
|---|---|
| **React SPA (bukan Tauri/Expo)** | Satu codebase, satu build toolchain, satu kali debug. PWA kasih installable + offline-read tanpa native app. |
| **PWA untuk mobile** | Add to Home Screen = app icon. Push notification untuk quota alert. Nggak perlu app store. |
| **Go backend** | 15+ akun butuh parallel quota polling. Goroutine = trivial di Go. Single binary = deploy gampang. |
| **SQLite** | Data kecil (akun, prompt, metadata). Zero-config, portable, backup = copy file. Complex query tetap bisa. |
| **File store di VPS** | Gambar/video di-serve lewat HTTP, bukan filesystem lokal. Backup jadi wajib — kalau VPS mati, data hilang. |
| **Backend custom** | Butuh logic kompleks: quota routing, proxy health, auto-select. BaaS nggak cukup fleksibel. |
| **VPS + reverse proxy** | Bisa diakses dari mana saja (termasuk HP di luar rumah). Butuh HTTPS + Caddy/Nginx. |

---

## 3. Skema Database

### accounts

```sql
CREATE TABLE accounts (
  id                    TEXT PRIMARY KEY,      -- ulid
  name                  TEXT NOT NULL,         -- label user, misal "Akun Testing 1"
  email                 TEXT,
  tier                  TEXT,                  -- 'Everyday Usage', 'High Usage', dll

  access_token_enc      TEXT NOT NULL,         -- OAuth device flow, encrypted at rest
  api_key_enc           TEXT,                  -- opsional (pay-as-you-go)
  auth_method           TEXT NOT NULL,         -- 'device' | 'apikey'

  proxy_id              TEXT REFERENCES proxies(id),

  quota_window_pct      INTEGER,               -- 0-100 (used %)
  quota_window_resets_at INTEGER,              -- unix seconds
  quota_weekly_pct      INTEGER,
  quota_weekly_resets_at INTEGER,
  quota_checked_at      INTEGER,               -- unix seconds, staleness check

  is_active             INTEGER DEFAULT 0,     -- akun sedang dipilih?
  last_used_at          INTEGER,
  created_at            INTEGER NOT NULL,
  updated_at            INTEGER NOT NULL
);
```

**Catatan:**
- `access_token_enc` di-encrypt dengan key dari environment. Jangan simpan plaintext.
- `quota_checked_at` untuk staleness: kalau > 5 menit, mark "perlu refresh" dan poll ulang.
- `is_active` state di backend, bukan di client. Mobile dan desktop lihat hal yang sama.

### proxies

```sql
CREATE TABLE proxies (
  id            TEXT PRIMARY KEY,
  name          TEXT NOT NULL,
  host          TEXT NOT NULL,
  port          INTEGER NOT NULL,
  username      TEXT,
  password_enc  TEXT,
  region        TEXT,                          -- 'SG', 'US', 'ID', dll

  is_active     INTEGER DEFAULT 1,
  last_check_at INTEGER,
  latency_ms    INTEGER,
  consecutive_failures INTEGER DEFAULT 0,

  created_at    INTEGER NOT NULL
);
```

**Health check:** backend ping tiap proxy setiap 5 menit. 3x gagal beruntun -> mark unhealthy, skip saat routing. UI tampilkan badge.

### prompts

```sql
CREATE TABLE prompts (
  id            TEXT PRIMARY KEY,
  title         TEXT NOT NULL,
  body          TEXT NOT NULL,                 -- template dengan {{variable}}
  category      TEXT NOT NULL,                 -- 'affiliate' | 'hook' | 'cta' | 'review' | ...
  source        TEXT NOT NULL,                 -- 'builtin' | 'user'
  variables     TEXT,                          -- JSON array: ["product", "niche"]

  usage_count   INTEGER DEFAULT 0,
  avg_rating    REAL,
  last_used_at  INTEGER,

  created_at    INTEGER NOT NULL,
  updated_at    INTEGER
);
```

**Kenapa `variables`?** Prompt affiliate sering butuh fill-in ("buat video affiliate untuk produk {{product}} di {{niche}}"). Simpan sebagai JSON array, app render form saat dipakai.

**Seed data:** 120+ prompt built-in di `seed/prompts.json`, di-import saat first run. User bisa edit/tambah/hapus tanpa deploy ulang.

### projects

```sql
CREATE TABLE projects (
  id            TEXT PRIMARY KEY,
  name          TEXT NOT NULL,
  description   TEXT,
  account_id    TEXT REFERENCES accounts(id),
  prompt_id     TEXT REFERENCES prompts(id),
  status        TEXT DEFAULT 'drafting',       -- 'drafting'|'generating'|'done'|'archived'
  created_at    INTEGER NOT NULL,
  updated_at    INTEGER
);
```

### assets

```sql
CREATE TABLE assets (
  id            TEXT PRIMARY KEY,
  project_id    TEXT REFERENCES projects(id),
  account_id    TEXT REFERENCES accounts(id),
  prompt_id     TEXT REFERENCES prompts(id),

  type          TEXT NOT NULL,                 -- 'image' | 'video'
  filename      TEXT NOT NULL,
  mime          TEXT NOT NULL,
  size_bytes    INTEGER NOT NULL,
  storage_path  TEXT NOT NULL,
  thumbnail_path TEXT,

  rating        INTEGER,                       -- 1-5, untuk belajar pola
  posted_at     INTEGER,
  posted_url    TEXT,

  created_at    INTEGER NOT NULL
);
```

**`rating` + `posted_url`** = fondasi untuk fitur "Cuan dashboard" nanti. Simpan sekarang, pakai nanti.

### jobs (future — dibuat sekarang, dipakai nanti)

```sql
CREATE TABLE jobs (
  id            TEXT PRIMARY KEY,
  project_id    TEXT REFERENCES projects(id),
  account_id    TEXT REFERENCES accounts(id),
  prompt_id     TEXT REFERENCES prompts(id),

  type          TEXT NOT NULL,                 -- 'image' | 'video' | 'text'
  status        TEXT DEFAULT 'pending',        -- 'pending'|'running'|'done'|'failed'
  error         TEXT,
  result_path   TEXT,

  started_at    INTEGER,
  finished_at   INTEGER,
  created_at    INTEGER NOT NULL
);
```

**Kenapa dibuat sekarang?** Migration lebih murah daripada rewrite. Begitu `jobs` ada, fitur batch/Pipeline tinggal aktif.

---

## 4. API Specification

### Auth

```
POST   /api/auth/device/start        -> mulai device flow, return user_code + verification_uri
POST   /api/auth/device/poll         -> cek status, return access_token kalau approved
POST   /api/auth/apikey              -> langsung simpan API key
GET    /api/auth/me                  -> info sesi app (bukan Muse)
```

### Accounts

```
GET    /api/accounts                 -> list semua akun + quota snapshot
POST   /api/accounts                 -> tambah akun (device flow / apikey)
GET    /api/accounts/:id
PATCH  /api/accounts/:id             -> update name, proxy, dll
DELETE /api/accounts/:id
POST   /api/accounts/:id/activate    -> set sebagai akun aktif
POST   /api/accounts/:id/refresh     -> paksa refresh quota
GET    /api/accounts/quota-summary   -> agregat: berapa akun siap, berapa habis
```

### Proxies

```
GET    /api/proxies
POST   /api/proxies
PATCH  /api/proxies/:id
DELETE /api/proxies/:id
POST   /api/proxies/:id/check        -> health check manual
GET    /api/proxies/health           -> status semua proxy
```

### Prompts

```
GET    /api/prompts?category=...&source=...
POST   /api/prompts
PATCH  /api/prompts/:id
DELETE /api/prompts/:id
POST   /api/prompts/:id/use          -> increment usage_count
GET    /api/prompts/categories
```

### Projects & Assets

```
GET    /api/projects
POST   /api/projects
PATCH  /api/projects/:id
DELETE /api/projects/:id

GET    /api/projects/:id/assets
POST   /api/projects/:id/generate    -> jalankan generate (image/video)
GET    /api/assets/:id
PATCH  /api/assets/:id               -> rating, posted_url
DELETE /api/assets/:id
GET    /api/assets/:id/file          -> serve file
GET    /api/assets/:id/thumbnail
```

### System

```
GET    /api/health                   -> backend alive
GET    /api/config                   -> config app (theme, dll)
POST   /api/backup/export            -> download semua data (zip)
POST   /api/backup/import            -> restore dari zip
WS     /api/ws                       -> push: quota update, job done, proxy health
```

---

## 5. Fitur per Fase

### Fase 1 — Fondasi (Week 1-2)

- [x] Project skeleton (Go + chi + SQLite + migration) — *sudah ada*
- [ ] Account CRUD + device login flow
- [ ] Token encrypted storage — *sudah ada*
- [ ] Quota poller (parallel goroutine, semua akun) — *sudah ada*
- [ ] Proxy CRUD + health check
- [ ] WebSocket push untuk quota update — *sudah ada*
- [ ] React SPA shell (Vite + React Router) + layar akun
- [ ] Deploy ke VPS (Caddy + systemd)

**Deliverable:** Buka website -> lihat 15+ akun -> tahu mana yang habis kuota -> switch akun sekali tap. Bisa diakses dari HP.

### Fase 2 — Studio (Week 3-4)

- [ ] Prompt library (seed 120+ dari JSON, user bisa tambah)
- [ ] Prompt variables (form auto-render)
- [ ] Generate image/video via Muse API
- [ ] File store + thumbnail (serve via HTTP)
- [ ] Project management
- [ ] Asset gallery dengan rating
- [ ] PWA manifest + service worker (installable, offline-read)

**Deliverable:** Pilih prompt -> generate -> lihat hasil -> rating. Install di HP sebagai app.

### Fase 3 — Intelligence (Week 5-6)

- [ ] Auto-select akun (routing berbasis kuota)
- [ ] Token reset countdown UI
- [ ] Export/import config
- [ ] Cuan dashboard (posting tracking, revenue per prompt)
- [ ] Prompt A/B testing (1 prompt -> multi akun)

**Deliverable:** App yang *memilih* untukmu, bukan cuma menampilkan.

### Fase 4 — Pipeline (Week 7+)

- [ ] Batch job scheduler
- [ ] Multi-account parallel generate
- [ ] Content calendar
- [ ] Auto-posting ke platform

**Deliverable:** "Generate 20 video jam 3 pagi" -> pagi sudah ada 20 draft.

---

## 6. Struktur Folder

```
muse-studio/
+-- cmd/
|   +-- server/
|   |   +-- main.go                 # entry point
|   +-- seed/
|       +-- main.go                 # import prompt built-in
+-- internal/
|   +-- account/
|   |   +-- manager.go              # CRUD + activate + encrypt
|   |   +-- quota.go                # IsStale, RemainingPct, BestCandidate
|   |   +-- id.go
|   +-- proxy/
|   |   +-- router.go
|   |   +-- health.go
|   +-- prompt/
|   |   +-- library.go
|   +-- project/
|   |   +-- project.go
|   |   +-- generate.go             # call Muse API
|   +-- asset/
|   |   +-- store.go                # file store (serve via HTTP)
|   |   +-- thumbnail.go
|   +-- job/
|   |   +-- scheduler.go            # Fase 4
|   +-- db/
|   |   +-- db.go
|   |   +-- time.go
|   |   +-- migrations/
|   |   |   +-- 001_init.sql
|   |   |   +-- 002_jobs.sql
|   +-- api/
|   |   +-- router.go               # chi router
|   |   +-- handlers.go             # semua endpoint
|   |   +-- time.go
|   |   +-- ws.go                   # websocket hub
|   +-- muse/
|       +-- client.go               # HTTP client + Snapshot types
+-- web/                            # React SPA (PWA)
|   +-- package.json
|   +-- vite.config.ts
|   +-- index.html
|   +-- src/
|   |   +-- main.tsx
|   |   +-- App.tsx
|   |   +-- routes/
|   |   |   +-- accounts.tsx        # daftar akun + quota
|   |   |   +-- studio.tsx          # prompt + generate
|   |   |   +-- assets.tsx          # galeri hasil
|   |   |   +-- settings.tsx        # proxy, backup
|   |   +-- components/
|   |   +-- lib/
|   |   |   +-- api.ts              # fetch wrapper
|   |   |   +-- ws.ts               # websocket client
|   |   +-- stores/                 # state (Zustand)
|   +-- public/
|       +-- manifest.json           # PWA manifest
|       +-- sw.js                   # service worker
+-- seed/
|   +-- prompts.json                # 120+ prompt built-in
+-- data/                           # runtime (gitignored)
|   +-- studio.db
|   +-- files/                      # gambar & video
|   +-- backups/
+-- deploy/
|   +-- Caddyfile                   # reverse proxy + HTTPS
|   +-- systemd/muse-studio.service
+-- go.mod
+-- Makefile
+-- README.md
```

### Kenapa Vite + React, bukan Next.js

Next.js kasih SSR, tapi kamu nggak butuh SEO — ini app personal di balik login. Vite: build lebih cepat, bundle lebih kecil, zero config. React Router untuk client-side routing sudah cukup.

### Kenapa Zustand, bukan Redux

State app ini kecil (daftar akun, quota, selected account). Zustand ~1KB, no boilerplate, no provider wrapper. Redux worth it kalau state kompleks — bukan di sini.

---

## 7. Keputusan yang Masih Terbuka

| # | Pertanyaan | Rekomendasi |
|---|---|---|
| 1 | ~~Tauri vs Expo~~ | **Resolved: React SPA + PWA.** Satu codebase, installable di HP. |
| 2 | Encryption key untuk token — dari mana? | Env variable `MUSE_ENCRYPTION_KEY`. Kalau hilang, token tidak terbaca. Simpan backup di file terpisah. |
| 3 | Rate limit Muse API per team — cukup 15 akun? | **Perlu dites.** Rate limit per team, tapi 15 akun = 15 team = 15x kuota. Cek actual response. |
| 4 | PWA offline? | **Read-only cache untuk v1.** Kuota & daftar akun bisa di-cache. Generate butuh online. |
| 5 | Multi-user? | **Single user v1.** Skema sudah support, tapi auth app belum. |
| 6 | VPS mana? | **Rekomendasi: VPS kecil (1GB RAM) + Caddy.** Caddy auto-HTTPS, single binary, reverse proxy ke Go. systemd untuk restart otomatis. |
| 7 | Backup ke mana? | **Wajib.** VPS bisa mati. Backup harian: `studio.db` + `files/` -> S3 / Backblaze / rsync ke PC. |
| 8 | Auth app (login ke Muse Studio)? | **Single user v1 = nggak perlu.** Tapi kalau di internet terbuka, minimal basic auth atau token di URL. Otherwise siapa pun lihat akunmu. |

---

## 8. Risiko Teknis

| Risiko | Dampak | Mitigasi |
|---|---|---|
| Device flow nggak support di semua region | Akun nggak bisa login | Proxy routing di layer auth juga |
| Token expiry nggak jelas (docs bilang no refresh token) | Akun tiba-tiba mati | App detect 401 -> mark akun "perlu re-login" -> notify |
| 15 akun x poll tiap 5 menit = 180 req/jam | Beban ke Muse API | Cache 5 menit, stagger poll (jangan barengan) |
| Video generation cuma 20 req/min | Batch lambat | Queue + parallel per akun (setiap team punya limit sendiri) |
| File store bengkak | Disk penuh | Auto-archive asset lama, kompresi thumbnail |
| **VPS mati / data hilang** | Semua akun + hasil hilang | Backup harian otomatis: `studio.db` + `files/` ke storage eksternal |
| **App terbuka ke internet tanpa auth** | Orang lain lihat akunmu | Basic auth atau token. Single user, tapi jangan anonymous. |
| **HTTPS + WebSocket di reverse proxy** | WS connection drop | Caddy handle ini otomatis. Pastikan `proxy_websocket` upgrade header benar. |
| **PWA cache basi** | Lihat kuota lama | Service worker: network-first untuk API, cache-first untuk asset statis. |

---

## 9. Definisi Sukses v1

App ini berhasil kalau:

1. Bisa import 15+ akun dalam < 5 menit
2. Lihat semua kuota dalam satu layar, dengan countdown reset
3. Switch akun sekali tap, tanpa re-login
4. Generate gambar/video dan lihat hasilnya di app
5. Prompt library jalan (built-in + user custom)
6. Bisa diakses dari HP dan di-install sebagai app (PWA)
7. Deploy di VPS dengan backup otomatis

**Bukan success kalau:** cuma jadi daftar akun dengan tombol refresh. Itu bukan studio, itu spreadsheet.

---

## 10. Stack Final

| Layer | Pilihan | Catatan |
|---|---|---|
| Backend | Go + chi + SQLite | Single binary, parallel goroutine |
| Frontend | React + Vite + React Router | Client-side routing, no SSR |
| State | Zustand | ~1KB, no boilerplate |
| Styling | Tailwind CSS | Utility-first, cepat iterasi |
| PWA | manifest.json + service worker | Installable, offline-read |
| Deploy | Docker + docker-compose | Multi-stage build, volume, health check |
| Reverse proxy | Caddy (container) | Auto-HTTPS, WebSocket upgrade |
| Backup | Container terpisah + volume | Rotate 7 hari, auto-delete |
| Auth app | Basic auth / token | Jangan anonymous di internet |

---

## 11. Docker

### Kenapa Docker

- Deploy & rollback konsisten — image yang sama di mana saja
- Multi-stage build = image kecil (binary Go saja, bukan toolchain)
- Volume mount = data persisten, gampang di-backup
- Health check = Docker tahu kapan container ready

### Dockerfile (multi-stage)

```dockerfile
# ---- Stage 1: Build Go binary ----
FROM golang:1.25-alpine AS go-builder
WORKDIR /build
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
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=go-builder /build/muse-studio ./muse-studio
COPY --from=web-builder /build/dist ./web/dist

EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/api/health || exit 1

ENTRYPOINT ["./muse-studio"]
```

**Kenapa `CGO_ENABLED=0`?** Pure Go SQLite (`modernc.org/sqlite`) nggak butuh CGO. Static binary = jalan di alpine tanpa libc. Image < 50MB.

**Kenapa `ldflags="-s -w"`?** Strip debug symbol. Binary lebih kecil ~30%.

### docker-compose.yml

```yaml
services:
  app:
    build: .
    container_name: muse-studio
    restart: unless-stopped
    environment:
      - MUSE_ENCRYPTION_KEY=${MUSE_ENCRYPTION_KEY}
      - DB_PATH=/data/studio.db
      - FILES_PATH=/data/files
      - PORT=8080
    volumes:
      - ./data:/data              # SQLite + gambar/video PERSISTEN
    ports:
      - "127.0.0.1:8080:8080"     # hanya lewat Caddy
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://localhost:8080/api/health"]
      interval: 30s
      timeout: 3s
      retries: 3
      start_period: 5s

  caddy:
    image: caddy:2-alpine
    container_name: muse-caddy
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./deploy/Caddyfile:/etc/caddy/Caddyfile:ro
      - caddy_data:/data
      - caddy_config:/config
    depends_on:
      app:
        condition: service_healthy

  backup:
    image: alpine:3.21
    container_name: muse-backup
    restart: unless-stopped
    volumes:
      - ./data:/data
      - ./data/backups:/backups
    command: >
      sh -c "while true; do
        ts=$$(date +%Y%m%d-%H%M%S);
        tar czf /backups/studio-$$ts.tar.gz /data/studio.db /data/files;
        find /backups -name 'studio-*.tar.gz' -mtime +7 -delete;
        sleep 86400;
      done"

volumes:
  caddy_data:
  caddy_config:
```

**Kenapa `127.0.0.1:8080`?** App nggak diekspos langsung ke internet. Caddy yang handle traffic. Satu pintu masuk = satu tempat setup TLS + WebSocket.

**Kenapa `condition: service_healthy`?** Caddy nggak start sebelum app siap.

### Caddyfile

```
muse.yourdomain.com {
    encode gzip

    # WebSocket upgrade
    @ws {
        header Upgrade websocket
    }
    handle @ws {
        reverse_proxy /api/ws app:8080
    }

    # Static React build
    handle /assets/* {
        root * /srv
        file_server
        header /assets/* Cache-Control "public, max-age=31536000, immutable"
    }

    # API + SPA fallback
    handle {
        reverse_proxy app:8080
        try_files {path} /index.html
    }

    # Basic auth (single user)
    basicauth {
        zazhil ${BASIC_AUTH_HASH}
    }
}
```

**Kenapa Caddy, bukan Nginx?** Auto-HTTPS (Let's Encrypt), WebSocket upgrade built-in, config 10x lebih pendek, single binary. Nginx butuh certbot + manual reload.

### .dockerignore

```
.git
data
web/node_modules
web/dist
*.exe
bin/
.env
```

**Kenapa penting?** Tanpa ini, `data/` (SQLite + gambar/video) ikut ke image = build lambat + image bengkak.

### Volume: aturan penting

```
./data  <-  HARUS di volume
  +-- studio.db      # SQLite
  +-- files/         # gambar & video
  +-- backups/       # hasil backup
```

Kalau `./data` nggak di-mount:
- `docker compose down` = **semua akun hilang**
- `docker compose up` setelah image baru = **data lama hilang**
- Backup = nggak bisa, karena data di dalam container

**Selalu cek:** `docker compose exec app ls /data` harus menampilkan `studio.db`.

---

## Catatan Environment

- Workspace `C:\Users\zazhil\Documents\Default Project` punya attribute **ReadOnly** di folder `Documents`, sehingga write gagal. Project ini hidup di `C:\Users\zazhil\muse-studio` yang writable.
- **Go belum terinstall** di mesin ini. Perlu install sebelum `go build` bisa jalan.
