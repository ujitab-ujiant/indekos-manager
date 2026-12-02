# Langkah Mulai — SaaS Manajemen Kos (Go + React + PostgreSQL)

Urutan dari komputer kosong sampai sesi pertama dengan agent. Perintah ditulis untuk **Windows 11 (PowerShell)**; di Linux/macOS pada dasarnya sama.
Nama folder proyek: `indekos` (nama teknis; merek menyusul).

---

## Langkah 1 — Pasang dan cek perangkat

| Perangkat | Pemasangan (contoh) | Cek |
|---|---|---|
| Go (versi stabil terbaru) | `winget install GoLang.Go` | `go version` |
| Node.js LTS (hanya untuk pengembangan web) | `winget install OpenJS.NodeJS.LTS` | `node -v` dan `npm -v` |
| Docker Desktop (untuk PostgreSQL dan Mailpit) | `winget install Docker.DockerDesktop` | `docker --version` |
| Git | `winget install Git.Git` | `git --version` |
| Klien PostgreSQL (`psql`) | Sudah ada di dalam kontainer; atau pasang PostgreSQL client | opsional |

Tutup dan buka ulang terminal setelah pemasangan. Aktifkan WSL2 bila Docker Desktop memintanya.

---

## Langkah 2 — Buat repositori dan folder

```powershell
mkdir indekos; cd indekos
git init
mkdir backend, web, docs, deploy
```

Salin file ke dalamnya:

| Salin ke | File |
|---|---|
| `docs/` | `SAAS-DOMAIN-MANAJEMEN.md`, `SAAS-KEPUTUSAN-V3.md`, `SAAS-PAKET-DAN-FITUR.md`, `indekos-saas-spesifikasi.md`, `indekos-manager-analisis.md`, `skema_inti.sql`, `uji_skema.py` |
| `docs/prompt/` | `PROMPT-SAAS-BACKEND.md`, `PROMPT-SAAS-WEB.md`, `LANGKAH-MULAI-SAAS.md` |
| akar repo | `AGENTS-SAAS.md` **diganti nama menjadi `AGENTS.md`** |

`.gitignore` di akar repo:

```
.env
.env.*
!.env.example
web/node_modules/
web/dist/
backend/bin/
storage/
*.csv
```

> File CSV data pribadi (daftar penghuni, laundry) **tidak boleh** masuk repo. Dokumen dan prompt lama (`PROMPT-FASE-0.md`, `PROMPT-FASE-1.md`) tidak dipakai lagi.

```powershell
git add .
git commit -m "Dokumen rancangan dan aturan agent"
```

---

## Langkah 3 — Jalankan PostgreSQL dan Mailpit (Docker)

Buat `deploy/docker-compose.yml`:

```yaml
services:
  db:
    image: postgres:16
    environment:
      POSTGRES_USER: indekos
      POSTGRES_PASSWORD: indekos_dev
      POSTGRES_DB: indekos
    ports: ["5432:5432"]
    volumes: ["pgdata:/var/lib/postgresql/data"]
  mailpit:
    image: axllent/mailpit
    ports: ["8025:8025", "1025:1025"]   # UI di http://localhost:8025
volumes:
  pgdata: {}
```

```powershell
docker compose -f deploy/docker-compose.yml up -d
docker compose -f deploy/docker-compose.yml ps
```

Kata sandi di atas hanya untuk pengembangan lokal. Citra resmi PostgreSQL sudah memuat ekstensi yang dibutuhkan (`btree_gist`, `citext`).

Buat dua database tambahan untuk uji skema dan uji otomatis:

```powershell
docker compose -f deploy/docker-compose.yml exec db psql -U indekos -c "create database indekos_uji;"
docker compose -f deploy/docker-compose.yml exec db psql -U indekos -c "create database indekos_test;"
```

---

## Langkah 4 — Uji skema (opsional tetapi disarankan)

Memastikan `skema_inti.sql` berjalan di PostgreSQL-mu. Perlu Python:

```powershell
pip install psycopg2-binary
$env:DATABASE_URL = "postgresql://indekos:indekos_dev@localhost:5432/indekos_uji"
python docs/uji_skema.py
```

Hasil yang diharapkan: `DDL: OK` dan `LULUS 49 | GAGAL 0`. Skrip ini hanya untuk database **kosong dan khusus uji**.
Tanpa Python: `Get-Content docs/skema_inti.sql | docker compose -f deploy/docker-compose.yml exec -T db psql -U indekos -d indekos_uji` (cukup untuk memastikan DDL berjalan).

---

## Langkah 5 — Siapkan backend Go

```powershell
cd backend
go mod init github.com/<akun-github>/indekos/backend     # ganti dengan jalur modulmu
go install github.com/pressly/goose/v3/cmd/goose@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
go install github.com/riverqueue/river/cmd/river@latest
cd ..
```

Pastikan `%USERPROFILE%\go\bin` ada di `PATH`, lalu cek `goose -version`, `sqlc version`, `oapi-codegen -version`.
Untuk linter (`golangci-lint`), ikuti petunjuk pemasangan resmi di situs proyeknya (cara pemasangan berubah antarversi).

Variabel lingkungan dev (`backend/.env`, jangan di-commit; buat juga `backend/.env.example` tanpa nilai rahasia):

```
DATABASE_URL=postgresql://indekos:indekos_dev@localhost:5432/indekos
TEST_DATABASE_URL=postgresql://indekos:indekos_dev@localhost:5432/indekos_test
SMTP_ADDR=localhost:1025
APP_BASE_URL=http://localhost:8080
```

Catatan peran database: migrasi dijalankan dengan peran **pemilik** (`indekos`); lalu lintas aplikasi harus memakai peran **non-pemilik** agar RLS berlaku (agent akan membuat peran `indekos_app` pada fase 0).

---

## Langkah 6 — Siapkan web (React + Vite)

```powershell
npm create vite@latest web -- --template react-ts
cd web
npm install
npm install react-router-dom @tanstack/react-query react-hook-form zod @hookform/resolvers openapi-fetch
npm install -D openapi-typescript tailwindcss @tailwindcss/vite
cd ..
```

Cek versi yang terpasang di `web/package.json`; agent akan menyesuaikan konfigurasi Tailwind dengan versi itu. Server pengembangan: `cd web; npm run dev` (hanya untuk pengembangan; produksi memakai berkas statis).

---

## Langkah 7 — Pasang skill Modern Web Guidance

Dari akar repo:

```powershell
npx modern-web-guidance@latest install
```

Pilih agent yang kamu pakai di VS Code. Uji tanpa agent:

```powershell
npx modern-web-guidance@latest search "dialog modal dengan tutup klik di luar"
npx modern-web-guidance@latest search "bottom navigation layar HP"
```

Alternatif pemasangan: `npx skills add GoogleChrome/modern-web-guidance` atau `gh skill install GoogleChrome/modern-web-guidance`.
Target Baseline sudah tertulis di `AGENTS.md` (Baseline Widely available).

---

## Langkah 8 — Commit kerangka

```powershell
git add .
git commit -m "Kerangka backend, web, dan docker compose"
```

---

## Langkah 9 — Sesi pertama dengan agent

1. Buka folder `indekos` di VS Code dan agent-mu.
2. **Sesi backend:** buka `docs/prompt/PROMPT-SAAS-BACKEND.md`, salin **Prompt dasar** + **B0 (Fondasi)** menjadi satu pesan.
3. Agent harus membalas dengan **rencana** lebih dulu. Periksa:
   - memakai `net/http` + `ServeMux` (tanpa framework), `pgx`, `sqlc`, `goose`, `river`;
   - memakai OpenAPI spec-first;
   - menjelaskan cara menyetel `app.workspace_id` per transaksi dan peran database non-pemilik;
   - skema memakai `skema_inti.sql` sebagai dasar migrasi (dengan `StatementBegin/End` pada fungsi);
   - daftar tes mencakup kebocoran antar-workspace.
4. Setelah rencana disetujui, agent mengimplementasikan dalam commit kecil.
5. **Sesi web (terpisah):** setelah B0 selesai dan `openapi.yaml` ada, jalankan **Prompt dasar web + W0** dari `PROMPT-SAAS-WEB.md`.

### Cek setelah fase 0

```powershell
cd backend
go build ./...
go test ./...
# jalankan API lalu cek:
curl http://localhost:8080/healthz
```

Dan di web: `npm run build` lalu pastikan `web/dist` terbentuk; API menyajikannya pada `http://localhost:8080`.

---

## Urutan berikutnya

Fase demi fase mengikuti `SAAS-KEPUTUSAN-V3.md` bagian 8: **B1 (identitas)** → **B2 (properti, kamar, RBAC)** → **B3 (penghuni, okupansi, kontrak)** → **B4 (tagihan)** → **B5 (pembayaran, ledger, deposit)** → **B6 (laporan, dokumen)** → **B7 (migrasi)**, masing-masing dipasangkan dengan sesi web **W1 sampai W7**.
Tiap sesi: prompt dasar + prompt fase, rencana dulu, persetujuan, implementasi, tes, lalu fase berikutnya hanya bila kriteria selesai terpenuhi.

---

## Masalah umum

| Gejala | Penyebab dan solusi |
|---|---|
| `docker compose` gagal berjalan | Docker Desktop belum menyala atau WSL2 belum aktif |
| Port 5432 sudah dipakai | Hentikan PostgreSQL lokal lain atau ubah pemetaan port di compose dan `DATABASE_URL` |
| `goose: command not found` | `%USERPROFILE%\go\bin` belum ada di `PATH`; buka ulang terminal |
| Migrasi gagal pada fungsi PL/pgSQL | Bungkus dengan `-- +goose StatementBegin` dan `-- +goose StatementEnd` |
| Galat `extension "btree_gist" is not available` | Pakai citra `postgres:16` resmi (sudah menyertakan ekstensi), bukan citra minimal |
| Lupa menyetel `app.workspace_id` | Kueri tidak mengembalikan baris (RLS); setel di awal setiap transaksi |
| `npx modern-web-guidance` tidak ditemukan | Cek `node -v` dan koneksi internet; coba alternatif pada Langkah 7 |
