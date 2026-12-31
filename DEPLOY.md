# Deploy ke VPS

## Prasyarat di VPS

```bash
# Cek Docker
docker --version
docker compose version

# Kalau belum ada:
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
newgrp docker
```

---

## Step 1 — Copy code ke VPS

Dari PC ini (setelah SSH key terinstall):

```bash
# Cara 1: scp
scp -r /mnt/c/Users/zazhil/muse-studio zazhil@192.168.8.119:~/

# Cara 2: git (kalau VPS punya akses GitHub)
# push dulu, lalu di VPS:
git clone <repo-url> ~/muse-studio
```

---

## Step 2 — Setup di VPS

```bash
ssh zazhil@192.168.8.119
cd ~/muse-studio

# Buat .env
cat > .env << 'EOF'
MUSE_ENCRYPTION_KEY=GENERATE_INI
BASIC_AUTH_HASH=GENERATE_INI
QUOTA_POLL_INTERVAL=5m
EOF

# Generate encryption key
openssl rand -hex 32

# Generate basic auth hash (butuh docker)
docker run --rm caddy:2-alpine caddy hash-password --plaintext 'passwordmu'
```

Edit `.env` dengan hasil generate.

---

## Step 3 — Setup domain

Di DNS provider:

```
Type: A
Name: studio  (atau subdomain pilihanmu)
Value: <IP VPS>
TTL: 300
```

Lalu edit `deploy/Caddyfile`:

```
studio.domainku.com {     # ← ganti
    ...
    basicauth {
        zazhil ${{BASIC_AUTH_HASH}}
    }
}
```

---

## Step 4 — Build & jalankan

```bash
cd ~/muse-studio

# Build
docker compose build

# Jalankan
docker compose up -d

# Cek
docker compose ps
docker compose logs -f
```

---

## Step 5 — Verifikasi

```bash
# Health check
curl http://localhost:8080/api/health

# Cek data persisten
docker compose exec app ls -la /data

# Cek dari luar
curl https://studio.domainku.com/api/health
```

Buka `https://studio.domainku.com` di browser.

---

## Useful commands

```bash
# Logs
docker compose logs -f app

# Restart
docker compose restart

# Stop
docker compose down

# Rebuild setelah ubah code
docker compose build && docker compose up -d

# Shell ke container
docker compose exec app sh

# Backup manual
docker compose exec app tar czf /data/backups/manual.tar.gz /data/studio.db /data/files
```

---

## Catatan VPS Ini

| Item | Nilai |
|---|---|
| Host | `192.168.8.119` (user: `root`) |
| Hostname | `armbian` |
| Arch | `aarch64` — image harus `linux/arm64` |
| OS | Armbian 26.11 (Ubuntu 24.04) |
| RAM | 1.8GB total — **tambah 2GB swap** sebelum build |
| Disk | 29GB, 6.4GB free (78% used) |
| Port 80 | Dipakai Nginx (BT Panel) |
| Tunnel | **Cloudflare** → `localhost:8080` |
| Domain | `studio.zazhil.my.id` |
| Auth | `zazhil` / `muse2026` |
| Existing | 3 container geez-oud-controller sudah jalan |

**Build lambat** — ARM + swap kecil. 10-15 menit itu normal.

### Cloudflare Tunnel

Tunnel pakai **token** (`/etc/cloudflared/token`), jadi ingress dikonfigurasi
dari dashboard Cloudflare, bukan config file lokal.

**PENTING:** Kalau Caddy dibuang, update tunnel ke `localhost:8080`:
1. Buka https://one.dash.cloudflare.com
2. Pilih tunnel → **Public Hostname**
3. Ubah URL dari `localhost:8443` ke `localhost:8080`

---

## Troubleshooting

### "Permission denied (publickey)"
SSH key belum terinstall di VPS. Lihat bagian atas file ini.

### "/go.sum: not found" saat build
`go.mod` ditulis manual tanpa generate `go.sum`. Fix: `COPY . .` dulu, lalu `go mod tidy` di stage build (sudah di Dockerfile).

### "npm ci needs package-lock.json"
`spackage.json` manual tanpa lockfile. Fix: pakai `npm install`, bukan `npm ci`.

### Build OOM (exit code 137)
RAM habis. Tambah swap:
```bash
sudo fallocate -l 2G /swapfile
sudo chmod 600 /swapfile
sudo mkswap /swapfile
sudo swapon /swapfile
```

### "Port 80/443 already in use"
Ada service lain pakai port. Cek:
```bash
sudo ss -tulpn | grep -E ':80|:443'
```
Stop yang bentrok, atau ubah port di `docker-compose.yml`.

### "Cannot connect to the Docker daemon"
User belum di group docker:
```bash
sudo usermod -aG docker $USER
# logout & login lagi
```

### Data hilang setelah rebuild
`./data` harus di-mount sebagai volume. Cek:
```bash
docker compose exec app ls /data
```
Kalau kosong, volume belum benar. Cek `docker-compose.yml`.

### HTTPS tidak jalan
Caddy butuh port 80 & 443 terbuka di firewall:
```bash
sudo ufw allow 80
sudo ufw allow 443
```

### WebSocket disconnect
Caddy harus forward upgrade header. Cek `deploy/Caddyfile` — blok `@ws` harus ada.

---

## Catatan

- **`./data` di volume** — kalau tidak, `docker compose down` = semua akun hilang
- **`127.0.0.1:8080`** — app tidak exposed langsung, Caddy satu pintu
- **`CGO_ENABLED=0`** — static binary, jalan di alpine, image < 50MB
- **Backup otomatis** — container `backup` jalan tiap 24 jam, rotate 7 hari
