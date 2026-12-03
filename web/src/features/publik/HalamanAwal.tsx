import { Link } from "react-router-dom";
import { Kartu } from "@/components/ui/Kartu";
import { Lencana } from "@/components/ui/Lencana";
import { usePlatformConfig } from "@/features/platform/usePlatformConfig";

const PRATINJAU_MODUL = [
  {
    judul: "Okupansi & Kontrak",
    ringkas: "Status kamar dihitung langsung dari kontrak dan masa sewa aktif.",
    badge: "Otomatis",
  },
  {
    judul: "Pembayaran Cepat",
    ringkas: "Catat pelunasan atau cicilan dalam beberapa ketukan dengan idempotensi.",
    badge: "Tertib",
  },
  {
    judul: "Ledger Kas & Deposit",
    ringkas: "Riwayat kas bersifat append-only dengan pembalik yang dapat diaudit.",
    badge: "Transparan",
  },
] as const;

export function HalamanAwal() {
  const { config } = usePlatformConfig();
  const { branding, halaman_awal: awal } = config;

  const kelasTombolUtama =
    "inline-flex min-h-11 items-center justify-center rounded-lg bg-[var(--color-marun)] px-5 py-2.5 text-sm font-medium text-white transition-colors hover:bg-[var(--color-marun-hover)]";
  const kelasTombolSekunder =
    "inline-flex min-h-11 items-center justify-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-5 py-2.5 text-sm font-medium text-[var(--color-teks)] transition-colors hover:bg-[var(--color-permukaan-halus)]";

  return (
    <div className="flex min-h-dvh flex-col bg-[var(--color-latar)] text-[var(--color-teks)]">
      <a
        href="#konten-utama"
        className="visually-hidden fixed top-2 left-2 z-50 rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white shadow-md"
      >
        Langsung ke konten utama
      </a>

      {/* Bilah navigasi publik adaptif */}
      <header className="border-b border-[var(--color-garis)] bg-[var(--color-permukaan)]">
        <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-6 lg:px-8">
          <Link to="/" className="inline-flex min-h-11 min-w-0 items-center gap-2.5">
            <span className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-[var(--color-garis)] bg-white p-1.5">
              <img
                src={branding.logo_url || "/brand/logo-mark.png"}
                alt=""
                width={28}
                height={28}
                decoding="async"
                className="h-7 w-7 object-contain"
              />
            </span>
            <span className="truncate text-base font-semibold tracking-tight text-[var(--color-teks)]">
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
        {/* Hero mobile-first 1 kolom -> desktop 2 kolom */}
        <section className="mx-auto w-full max-w-6xl px-4 py-10 sm:px-6 lg:px-8 lg:py-16">
          <div className="grid grid-cols-1 gap-8 lg:grid-cols-12 lg:items-center lg:gap-10">
            <div className="min-w-0 space-y-5 lg:col-span-7">
              <Lencana varian="emas">{branding.slogan}</Lencana>
              <h1 className="text-3xl font-semibold tracking-tight text-[var(--color-teks)] sm:text-4xl">
                {awal.judul}
              </h1>
              <p className="max-w-2xl text-base text-[var(--color-teks-sekunder)]">
                {awal.subjudul}
              </p>

              <div className="flex flex-wrap items-center gap-3 pt-1">
                {awal.tampil_tombol_daftar_pemilik ? (
                  <Link
                    to="/daftar-pemilik"
                    state={{
                      pesanKonteks:
                        "Masuk atau buat akun terlebih dahulu untuk mengajukan pendaftaran pemilik kos.",
                    }}
                    className={kelasTombolUtama}
                  >
                    Daftar sebagai Pemilik Kos
                  </Link>
                ) : (
                  <Link to="/masuk" className={kelasTombolUtama}>
                    Masuk ke Workspace
                  </Link>
                )}

                <Link to="/masuk" className={kelasTombolSekunder}>
                  Masuk
                </Link>

                {awal.tampil_tombol_aktivasi_penghuni ? (
                  <Link to="/undangan" className={kelasTombolSekunder}>
                    Aktivasi Penghuni &amp; Staf
                  </Link>
                ) : null}
              </div>
            </div>

            <div className="min-w-0 lg:col-span-5">
              <Kartu
                judul="Alur Kerja Terpadu"
                subjudul="Dirancang untuk pemilik banyak properti kos maupun penjaga cabang"
              >
                <ul className="space-y-3">
                  {PRATINJAU_MODUL.map((item) => (
                    <li
                      key={item.judul}
                      className="rounded-lg border border-[var(--color-garis)] bg-[var(--color-latar)] p-3"
                    >
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <p className="text-sm font-semibold text-[var(--color-teks)]">
                          {item.judul}
                        </p>
                        <Lencana varian="marun">{item.badge}</Lencana>
                      </div>
                      <p className="mt-1 text-xs text-[var(--color-teks-sekunder)]">
                        {item.ringkas}
                      </p>
                    </li>
                  ))}
                </ul>
              </Kartu>
            </div>
          </div>
        </section>

        {/* Keunggulan inti dengan grid intrinsik aman zoom */}
        <section
          aria-labelledby="judul-keunggulan"
          className="border-t border-[var(--color-garis)] bg-[var(--color-permukaan)] py-10 lg:py-14"
        >
          <div className="mx-auto w-full max-w-6xl space-y-6 px-4 sm:px-6 lg:px-8">
            <div className="max-w-2xl space-y-1.5">
              <h2
                id="judul-keunggulan"
                className="text-xl font-semibold tracking-tight text-[var(--color-teks)] sm:text-2xl"
              >
                Keunggulan Operasional
              </h2>
              <p className="text-sm text-[var(--color-teks-sekunder)]">
                Data kamar, penagihan, dan kas tetap konsisten tanpa duplikasi pencatatan.
              </p>
            </div>

            <div
              className="grid gap-4"
              style={{
                gridTemplateColumns: "repeat(auto-fit, minmax(min(100%, 16rem), 1fr))",
              }}
            >
              {awal.daftar_keunggulan.map((poin, idx) => (
                <Kartu key={`${idx}-${poin}`}>
                  <div className="flex items-start gap-3">
                    <span
                      aria-hidden="true"
                      className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--color-marun-garis)] bg-[var(--color-marun-lembut)] text-xs font-semibold tabular-nums text-[var(--color-marun)]"
                    >
                      0{idx + 1}
                    </span>
                    <p className="text-sm font-medium text-[var(--color-teks)]">{poin}</p>
                  </div>
                </Kartu>
              ))}
            </div>
          </div>
        </section>
      </main>

      <footer className="border-t border-[var(--color-garis)] bg-[var(--color-permukaan)]">
        <div className="mx-auto flex w-full max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-5 text-xs text-[var(--color-teks-sekunder)] sm:px-6 lg:px-8">
          <p>
            <span className="font-semibold text-[var(--color-teks)]">{branding.nama}</span> &mdash;{" "}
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
          </div>
        </div>
      </footer>
    </div>
  );
}
