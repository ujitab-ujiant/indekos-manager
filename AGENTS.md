# AGENTS.md — SaaS Manajemen Kos

> Di repositori, simpan file ini sebagai `AGENTS.md` di akar (untuk Claude Code, salin juga ke `CLAUDE.md`).
> Acuan: `docs/SAAS-DOMAIN-MANAJEMEN.md` (domain inti), `docs/SAAS-KEPUTUSAN-V3.md` (keputusan), `docs/skema_inti.sql` (skema), `docs/indekos-saas-spesifikasi.md` (identitas, RBAC, modul).
> Paket gratis/berbayar: `docs/SAAS-PAKET-DAN-FITUR.md`. Baca **hanya bagian yang relevan** dengan tugas. Daftar bagian: `grep -n '^## \|^### ' docs/<berkas>`.

## Proyek
SaaS manajemen kos multi-workspace (satu pemilik banyak properti). Inti: kamar, okupansi, kontrak, tagihan, pembayaran, ledger kas, deposit, laporan.
Nama merek belum final; nama teknis: `indekos`. Jangan menanam nama merek di kode (ambil dari konfigurasi).

## Stack (tetap)
- **Backend:** Go (versi stabil terbaru), **`net/http` native** dengan `ServeMux` berpola method dan path. **Tanpa framework web.**
  `pgx` v5, `sqlc`, `goose`, `river` (antrean di PostgreSQL), `log/slog`, `oapi-codegen` (spec-first).
- **Database:** PostgreSQL 16. Migrasi `goose` (fungsi PL/pgSQL memakai `-- +goose StatementBegin/End`).
- **Web:** React + Vite + TypeScript, build statis (tanpa Node.js di produksi). React Router, TanStack Query, react-hook-form + zod, Tailwind CSS.
  Klien API dibangkitkan dari OpenAPI (`openapi-typescript` + `openapi-fetch`). **Jangan menulis tipe API manual.**
- **Mobile (nanti):** Kotlin + Jetpack Compose memakai API yang sama.
- Pustaka baru hanya dengan persetujuan; jelaskan alasan dan alternatif bawaan.

## Aturan data (tidak boleh dilanggar)
- **Uang = `int64` rupiah.** Tidak ada `float` untuk uang. Pembulatan memakai aturan di domain (bawaan Rp1.000), dengan fungsi tunggal yang diuji.
- **Tanggal sewa/jatuh tempo = tipe `date`** (di Go: tipe tanggal sendiri atau `time.Time` pada zona properti yang dinormalkan ke tengah malam; jangan mencampur dengan `timestamptz`). Rentang **setengah-terbuka** `[mulai, selesai)`.
- **Zona waktu per properti** (bawaan Asia/Jakarta). "Hari ini" selalu dihitung pada zona properti, bukan zona server.
- **Semua tabel domain membawa `workspace_id`**; FK komposit `(workspace_id, id)`. Aplikasi menyetel `set_config('app.workspace_id', <uuid>, true)` di awal **setiap transaksi**; lalu lintas aplikasi memakai peran database **non-pemilik** agar RLS berlaku.
- Status turunan (status kamar, `lunas/telat/sebagian`, saldo rekening/deposit) **dihitung dari data**, bukan disimpan.
- **Ledger kas append-only.** Koreksi = entri pembalik. Tidak ada `UPDATE`/`DELETE` pada `transaksi`.
- Operasi yang mengubah beberapa tabel: **satu transaksi database**; kunci baris dengan `SELECT ... FOR UPDATE` bila perlu (mis. kamar saat booking/pindah).
- Operasi uang **idempoten** (`Idempotency-Key`; `kunci_idempoten` pada tagihan).
- Job `river` dimasukkan **dalam transaksi yang sama** dengan perubahan datanya (`InsertTx`).

## Sinkronus dan asinkron
Sinkronus untuk kebenaran data (booking/hold, kontrak, pindah kamar, pembayaran, alokasi, ledger). Asinkron untuk notifikasi, email, PDF, retensi, impor, kedaluwarsa. Jangan membuat WebSocket/Redis tanpa diminta.

## API
- Spec-first: ubah `backend/openapi/openapi.yaml` **lebih dulu**, bangkitkan kode server dan klien, lalu implementasi.
- Prefiks `/api/v1`. Galat seragam `{kode, pesan, detail}`. Paginasi kursor. `ETag/If-Match` pada perubahan data utama.
- Urutan middleware: recover → request-id → logging → rate-limit → autentikasi → konteks workspace → otorisasi (izin + cakupan properti) → handler → audit (aksi sensitif).
- Pemeriksaan izin dilakukan **di server** pada setiap permintaan. Menyembunyikan menu di klien bukan pengamanan.

## Keamanan
- Password `argon2id`; token akses singkat; refresh token berputar, disimpan sebagai hash; 2FA TOTP wajib untuk Dev Admin dan Owner.
- Respons dan log **tidak** memuat password, token, nomor KTP, atau isi dokumen. Nomor KTP: enkripsi kolom + HMAC untuk pencarian.
- Berkas privat hanya lewat URL bertanda tangan berumur pendek. Rahasia dari variabel lingkungan; sediakan `.env.example`.
- Data pribadi nyata dilarang di repo, tes, dan log. Tes memakai data fiktif.

## UI web: mobile-first dan adaptif
- Mulai dari lebar **360 px**, perluas dengan breakpoint `min-width`. Bottom bar di HP, sidebar di layar lebar. Target sentuh ≥ 44 px. Tidak ada gulir horizontal halaman.
- Form satu kolom; `inputmode="decimal"` untuk jumlah uang; `type="tel"` untuk nomor; tombol utama *sticky* di HP. Daftar berbentuk kartu di HP.
- Format uang dengan `Intl.NumberFormat('id-ID')`; tanggal dengan zona properti; teks Indonesia.
- **Utamakan HTML/CSS bawaan peramban** (`<dialog>`, Popover, `<details>`, `:user-invalid`, container queries). Tambahkan pustaka hanya bila platform tidak cukup.
- **Gunakan skill Modern Web Guidance sebelum menulis HTML/CSS/JS UI:** `npx modern-web-guidance@latest search "<kebutuhan>"` lalu `... retrieve "<id>"`.
  This project's Baseline target is Baseline Widely available.
- **Gunakan arah desain `DESIGN.md` dan skill `anti-slop`** (`.agents/skills/antislop`, `antislop-ui`, `antislop-layoutmobile`, `antislop-human`, `antislop-copywriting`) dalam mode **DURING** untuk seluruh pekerjaan UI, dan tutup dengan laporan **Delivery Gate PASS/FAIL**.
- Alur terpenting harus ringan: **catat pembayaran dalam beberapa ketukan** (domain bagian 6.1).
- Periksa di 360×800, 768×1024, 1280×800 dan Lighthouse mobile (Performance + Accessibility).

## Konvensi kode
- Bahasa: kode dan komentar teknis boleh Inggris atau Indonesia, **konsisten**; nama tabel dan istilah domain mengikuti dokumen (Indonesia: `kamar`, `kontrak`, `tagihan`). Pesan ke pengguna selalu Indonesia.
- Struktur backend **per fitur** (bukan per lapisan): `internal/domain/<fitur>/` berisi `model.go` (tipe), `rules.go` (aturan murni; **dilarang** meng-import `store` atau `net/http`) dan `service.go` (orkestrasi: buka transaksi + set workspace, panggil `store` dan `rules`, enqueue job, audit).
  `internal/store` = kode hasil sqlc + helper transaksi; `queries/*.sql` = input sqlc; `internal/httpx` = handler tipis (parse -> panggil service -> respons) + routing + middleware.
  Arah import: `httpx -> service -> rules/store`. **Jangan membuat paket `models`, `utils`, atau `helpers` global.**
- Format: `gofmt`/`goimports`, `golangci-lint`; web: ESLint + Prettier, TypeScript `strict`.
- Tes: tabel-driven; **tes domain tidak memakai mock database** (pakai PostgreSQL sungguhan lewat kontainer); tes kebocoran antar-workspace untuk setiap endpoint baru.
- Jalankan tes dan linter sebelum menyatakan selesai.

## Cara bekerja
1. Mulai dengan **rencana** (ringkasan pemahaman, asumsi/pertanyaan, daftar file dan migrasi, daftar tes). Tunggu persetujuan.
2. Implementasi dalam commit kecil. Di akhir: cara menjalankan, hasil tes, dan hal yang perlu diverifikasi manual.
3. Bila dokumen bertentangan atau ada celah, catat dan tanya. Jangan mengubah dokumen rancangan tanpa diminta.
4. Satu fase per sesi. Jangan mengerjakan fitur di luar fase.
