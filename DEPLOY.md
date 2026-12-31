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

## Step 3 — Setup Cloudflare Tunnel

App ini tidak pakai Caddy. **Cloudflare Tunnel** yang handle:
- Reverse proxy → `localhost:8080`
- HTTPS (Let's Encrypt via Cloudflare)
- CDN gratis
- DDoS protection

**Setup:**
1. Buka https://one.dash.cloudflare.com
2. Networks → Tunnels → pilih tunnel-mu
3. **Public Hostname** → Add:
   - Subdomain: `studio`
   - Domain: `zazhil.my.id`
   - Type: HTTP
   - URL: `localhost:8080`
4. Save

**DNS:** Cloudflare Tunnel otomatis handle DNS. Tidak perlu A record manual.

> **Catatan:** Caddy pernah dipakai, lalu dibuang karena redundan dengan Tunnel.
> Kalau kamu lihat referensi Caddy di DEPLOY.md lama, abaikan saja.

---

## Step 4 — Deploy (pull image, JANGAN build di VPS)

```bash
cd ~/muse-studio
bash deploy/pull-and-run2.sh
```

Script ini:
1. Login GHCR
2. Pull image terbaru
3. Update `docker-compose.yml` ke image pulled
4. `docker compose up -d --force-recreate`
5. Tunggu health check
6. Test endpoint

**Kenapa pull, bukan build?** Build Go di ARM + swap = 15 menit, sering TLS timeout.
Pull image dari GHCR = 2 detik. GitHub Actions yang build (x86, 7GB RAM).

---

## Step 5 — Seed prompt

```bash
docker compose exec -T app ./muse-seed
```

Import 25 prompt built-in (idempotent — aman dijalankan ulang).

---

## Step 6 — Verifikasi

```bash
# Health check
curl http://localhost:8080/api/health

# Cek data persisten
docker compose exec app ls -la /data

# Cek dari luar (lewat tunnel)
curl https://studio.zazhil.my.id/api/health
curl -u zazhil:muse2026 https://studio.zazhil.my.id/
```

Buka `https://studio.zazhil.my.id` di browser.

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
| Host | `192.168.8.119` (user: `root`) — **IP privat LAN** |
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

### Kenapa deploy job GitHub Actions selalu gagal?

`appleboy/ssh-action` connect ke VPS dari **Azure eastus2** (GitHub runner).
Tapi VPS di **LAN** (`192.168.8.119`) — IP privat, nggak reachable dari internet.

```
GitHub Actions (Azure) ──✗──> 192.168.8.119  (LAN, privat)
PC kamu (LAN)         ──✓──> 192.168.8.119
```

**Solusi:** deploy manual dari PC setelah build sukses:

```bash
ssh root@192.168.8.119 "cd ~/muse-studio && bash deploy/pull-and-run2.sh"
```

Atau kalau VPS punya Tailscale/public IP, tambah `known_hosts` + pakai itu.

**Build lambat** — ARM + swap kecil. 10-15 menit itu normal. Tapi kita nggak build di VPS lagi — pull image dari GHCR = 2 detik.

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
Cloudflare Tunnel yang handle HTTPS, bukan Caddy. Cek:
1. Tunnel status di dashboard = healthy
2. Public Hostname → URL = `localhost:8080`
3. Cloudflare proxy = ON (orange cloud)

### WebSocket disconnect
Cloudflare Tunnel support WebSocket otomatis. Kalau putus, cek:
- `web/src/lib/ws.ts` — auto-reconnect
- Cloudflare dashboard → Tunnel → metrics

---

## Catatan

- **`./data` di volume** — kalau tidak, `docker compose down` = semua akun hilang
- **`127.0.0.1:8080`** — app tidak exposed langsung, Tunnel satu pintu
- **`CGO_ENABLED=0`** — static binary, jalan di alpine, image < 50MB
- **Backup otomatis** — container `backup` jalan tiap 24 jam, rotate 7 hari
- **Selalu pull image** — jangan build di VPS. GitHub Actions yang build.
