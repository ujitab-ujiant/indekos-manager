import { Link } from "react-router-dom";
import { Lencana } from "@/components/ui/Lencana";
import { usePlatformConfig } from "@/features/platform/usePlatformConfig";

const FITUR_JELAJAH_PUBLIK = [
  {
    nomor: "01",
    judul: "Cari wilayah & kos terdekat",
    ringkas: "Telusuri kos berdasarkan area, kota, atau jarak dari lokasi yang dituju.",
  },
  {
    nomor: "02",
    judul: "Filter harga, tipe, & fasilitas",
    ringkas: "Bandingkan kamar yang benar-benar masih kosong sebelum menghubungi pemilik.",
  },
  {
    nomor: "03",
    judul: "Jadwalkan survei & pantau Kost Saya",
    ringkas: "Setelah menghuni, cek kontrak, tagihan bulanan, dan pengumuman di akun yang sama.",
  },
] as const;

export function HalamanAwal() {
  const { config } = usePlatformConfig();
  const { branding, halaman_awal: awal } = config;

  const kelasTombolUtama =
    "inline-flex min-h-11 items-center justify-center rounded-lg bg-[var(--color-marun)] px-5 py-2.5 text-sm font-medium text-white transition-colors hover:bg-[var(--color-marun-hover)] active:bg-[#52101e] active:translate-y-px";
  const kelasTombolSekunder =
    "inline-flex min-h-11 items-center justify-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-5 py-2.5 text-sm font-medium text-[var(--color-teks)] transition-colors hover:bg-[var(--color-permukaan-halus)] active:bg-[var(--color-garis)] active:translate-y-px";

  return (
    <div className="flex min-h-dvh flex-col bg-[var(--color-latar)] text-[var(--color-teks)]">
      <a
        href="#konten-utama"
        className="visually-hidden fixed top-2 left-2 z-50 rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white"
      >
        Langsung ke konten utama
      </a>

      {/* Bilah navigasi publik adaptif */}
      <header className="border-b border-[var(--color-garis)] bg-[var(--color-permukaan)]">
        <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6 lg:px-8">
          <Link to="/" className="inline-flex min-h-11 min-w-0 items-center gap-2.5">
            <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-lg border border-[var(--color-garis)] bg-white p-1.5">
              <img
                src={branding.logo_url || "/brand/logo-mark.png"}
                alt=""
                width={28}
                height={28}
                decoding="async"
                className="h-7 w-7 object-contain"
              />
            </span>
            <span className="font-display truncate text-base font-semibold tracking-tight text-[var(--color-teks)]">
              {branding.nama}
            </span>
          </Link>

          <nav aria-label="Navigasi publik" className="flex flex-wrap items-center gap-2">
            <Link to="/masuk" className={kelasTombolSekunder}>
              Masuk
            </Link>
            <Link to="/daftar" className={kelasTombolUtama}>
              Daftar Akun
            </Link>
          </nav>
        </div>
      </header>

      <main id="konten-utama" className="flex-1">
        {/* Hero: untuk pengguna umum, pencari kos, dan penghuni */}
        <section className="mx-auto w-full max-w-6xl px-4 py-10 sm:px-6 lg:px-8 lg:py-16">
          <div className="grid grid-cols-1 gap-8 lg:grid-cols-12 lg:items-center lg:gap-12">
            <div className="min-w-0 space-y-5 lg:col-span-7">
              <p className="text-sm font-medium text-[var(--color-emas)]">{branding.slogan}</p>
              <h1 className="font-display text-[clamp(1.875rem,1.35rem+2vw,2.75rem)] leading-[1.15] font-semibold tracking-tight text-[var(--color-teks)]">
                {awal.judul}
              </h1>
              <p className="max-w-2xl text-base text-[var(--color-teks-sekunder)]">
                {awal.subjudul}
              </p>

              <div className="flex flex-wrap items-center gap-3 pt-1">
                <Link to="/daftar" className={kelasTombolUtama}>
                  Daftar Gratis
                </Link>
                <Link to="/masuk" className={kelasTombolSekunder}>
                  Masuk
                </Link>
              </div>

              {awal.tampil_tombol_aktivasi_penghuni ? (
                <p className="text-sm text-[var(--color-teks-sekunder)]">
                  Sudah menghuni kos dan menerima tautan undangan?{" "}
                  <Link
                    to="/undangan"
                    className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
                  >
                    Aktivasi Penghuni &amp; Staf
                  </Link>
                </p>
              ) : null}
            </div>

            <div className="min-w-0 lg:col-span-5">
              <section
                aria-labelledby="judul-direktori-jelajah"
                className="rounded-xl border border-[var(--color-garis)] bg-[var(--color-permukaan)] p-5 sm:p-6"
              >
                <div className="flex flex-wrap items-start justify-between gap-2 border-b border-[var(--color-garis)] pb-3.5">
                  <div className="min-w-0">
                    <h2
                      id="judul-direktori-jelajah"
                      className="text-base font-semibold text-[var(--color-teks)]"
                    >
                      Jelajah &amp; Pencarian Kos
                    </h2>
                    <p className="mt-0.5 text-xs text-[var(--color-teks-sekunder)]">
                      Satu akun dimulai sebagai Pengguna: cari kos hingga pantau hunian aktif.
                    </p>
                  </div>
                  <Lencana varian="netral">Segera hadir</Lencana>
                </div>

                <ol className="divide-y divide-[var(--color-garis)]">
                  {FITUR_JELAJAH_PUBLIK.map((item) => (
                    <li key={item.nomor} className="flex items-start gap-3.5 py-3.5 last:pb-0">
                      <span className="font-mono text-xs font-semibold tabular-nums text-[var(--color-marun)]">
                        {item.nomor}
                      </span>
                      <div className="min-w-0">
                        <p className="text-sm font-semibold text-[var(--color-teks)]">
                          {item.judul}
                        </p>
                        <p className="mt-0.5 text-xs text-[var(--color-teks-sekunder)]">
                          {item.ringkas}
                        </p>
                      </div>
                    </li>
                  ))}
                </ol>
              </section>
            </div>
          </div>
        </section>

        {/* Section bawah: ritme editorial 2-kolom khusus pemilik kos (gaya Buka Toko) */}
        {awal.tampil_tombol_daftar_pemilik ? (
          <section
            aria-labelledby="judul-pemilik-kos"
            className="border-t border-[var(--color-garis)] bg-[var(--color-permukaan)] py-12 lg:py-16"
          >
            <div className="mx-auto grid w-full max-w-6xl grid-cols-1 gap-8 px-4 sm:px-6 lg:grid-cols-12 lg:items-start lg:gap-12 lg:px-8">
              <div className="space-y-4 lg:col-span-5">
                <p className="text-xs font-semibold text-[var(--color-marun)]">
                  Untuk pemilik dan pengelola kos
                </p>
                <h2
                  id="judul-pemilik-kos"
                  className="font-display text-[clamp(1.5rem,1.2rem+1.1vw,2rem)] leading-tight font-semibold tracking-tight text-[var(--color-teks)]"
                >
                  {awal.judul_pemilik || "Punya kos sendiri tapi bingung pencatatan?"}
                </h2>
                <p className="text-sm text-[var(--color-teks-sekunder)]">
                  {awal.subjudul_pemilik ||
                    "Dari akun yang sama, beralih ke mode Pemilik untuk mencatat kamar, kontrak, pembayaran cepat, dan laporan kas secara tertib."}
                </p>
                <p className="text-xs text-[var(--color-teks-redup)]">
                  Satu akun untuk semua: masuk atau daftar gratis dulu, lalu ajukan verifikasi
                  properti untuk membuka mode Pemilik.
                </p>
                <div className="pt-1">
                  <Link
                    to="/daftar-pemilik"
                    state={{
                      pesanKonteks:
                        "Masuk dengan akun Anda, atau daftar akun gratis dulu. Setelah itu Anda diarahkan ke pengajuan verifikasi pemilik kos.",
                    }}
                    className={kelasTombolUtama}
                  >
                    Mulai Kelola Kos
                  </Link>
                </div>
              </div>

              <div className="lg:col-span-7">
                <ol className="divide-y divide-[var(--color-garis)] border-t border-b border-[var(--color-garis)]">
                  {awal.daftar_keunggulan.map((poin, idx) => (
                    <li key={`${idx}-${poin}`} className="flex items-baseline gap-4 py-4">
                      <span className="font-mono text-xs font-semibold tabular-nums text-[var(--color-marun)]">
                        {String(idx + 1).padStart(2, "0")}
                      </span>
                      <p className="text-sm font-medium text-[var(--color-teks)] sm:text-base">
                        {poin}
                      </p>
                    </li>
                  ))}
                </ol>
              </div>
            </div>
          </section>
        ) : null}
      </main>

      <footer className="border-t border-[var(--color-garis)] bg-[var(--color-latar)]">
        <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-5 text-xs text-[var(--color-teks-sekunder)] sm:px-6 lg:px-8">
          <p>
            <span className="font-semibold text-[var(--color-teks)]">{branding.nama}</span> &middot;{" "}
            {branding.slogan}
          </p>
          <div className="flex flex-wrap items-center gap-4">
            <Link
              to="/masuk"
              className="inline-flex min-h-11 items-center hover:text-[var(--color-teks)]"
            >
              Masuk
            </Link>
            <Link
              to="/daftar"
              className="inline-flex min-h-11 items-center hover:text-[var(--color-teks)]"
            >
              Daftar Akun
            </Link>
            <Link
              to="/undangan"
              className="inline-flex min-h-11 items-center hover:text-[var(--color-teks)]"
            >
              Aktivasi Undangan
            </Link>
            <Link
              to="/daftar-pemilik"
              className="inline-flex min-h-11 items-center hover:text-[var(--color-teks)]"
            >
              Mulai Kelola Kos
            </Link>
          </div>
        </div>
      </footer>
    </div>
  );
}
