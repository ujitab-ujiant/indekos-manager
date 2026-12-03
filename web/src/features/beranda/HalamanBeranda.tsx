import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { Kartu } from "@/components/ui/Kartu";
import { Lencana, type VarianLencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { useAuth } from "@/features/auth/authContext";
import { unwrapApi } from "@/lib/api/client";
import { ApiError, pesanGalatAman } from "@/lib/api/errors";

const LABEL_STATUS_PENGAJUAN: Record<string, { label: string; varian: VarianLencana }> = {
  draf: { label: "Draf belum dikirim", varian: "netral" },
  menunggu_review: { label: "Menunggu tinjauan", varian: "emas" },
  sedang_ditinjau: { label: "Sedang ditinjau", varian: "emas" },
  perlu_revisi: { label: "Perlu revisi", varian: "peringatan" },
  ditolak: { label: "Ditolak", varian: "bahaya" },
  disetujui: { label: "Disetujui", varian: "sukses" },
};

export function HalamanBeranda() {
  const { api, sesi, modeAktif } = useAuth();

  const punyaWorkspaceKelola = Boolean(sesi?.keanggotaan && sesi.keanggotaan.length > 0);
  const wajib2FA =
    Boolean(sesi?.pengguna.peranPlatform) ||
    Boolean(sesi?.keanggotaan?.some((k) => k.peran_sistem === "owner"));
  const belumAktif2FA = wajib2FA && !sesi?.pengguna.totpAktif;

  const queryOnboarding = useQuery({
    queryKey: ["onboarding", "owner"],
    queryFn: async () => {
      try {
        return await api.GET("/api/v1/onboarding/owner").then(unwrapApi);
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          return null;
        }
        throw err;
      }
    },
  });

  const queryKesiapan = useQuery({
    queryKey: ["api-kesehatan"],
    queryFn: async () => {
      const [health, ready] = await Promise.all([
        api.GET("/healthz").then(unwrapApi),
        api.GET("/readyz").then(unwrapApi),
      ]);
      return { health, ready };
    },
  });

  const pengajuan = queryOnboarding.data;
  const infoStatus = pengajuan ? LABEL_STATUS_PENGAJUAN[pengajuan.status] : null;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="font-display text-[clamp(1.375rem,1.1rem+1vw,1.75rem)] font-semibold tracking-tight text-[var(--color-teks)]">
            Halo, {sesi?.pengguna.nama ?? "Pengguna"}
          </h1>
          <p className="mt-1 text-sm text-[var(--color-teks-sekunder)]">
            Konteks aktif:{" "}
            <span className="font-medium text-[var(--color-teks)]">{modeAktif?.label ?? "-"}</span>
          </p>
        </div>

        <Link
          to="/profil"
          className="inline-flex min-h-11 items-center justify-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-4 py-2 text-sm font-medium text-[var(--color-teks)] transition-colors hover:bg-[var(--color-permukaan-halus)] active:bg-[var(--color-garis)]"
        >
          Pengaturan Akun &amp; Mode
        </Link>
      </div>

      {sesi?.pengguna.emailTerverifikasi === false ? (
        <Kartu>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="min-w-0 space-y-1">
              <div className="flex items-center gap-2">
                <Lencana varian="peringatan">Perlu Verifikasi</Lencana>
                <p className="text-sm font-semibold text-[var(--color-teks)]">
                  Alamat email belum diverifikasi
                </p>
              </div>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                Buka tautan verifikasi yang dikirim ke kotak masuk email Anda untuk membuka
                pendaftaran pemilik kos.
              </p>
            </div>
            <Link
              to="/verifikasi-email"
              className="inline-flex min-h-11 items-center justify-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-4 py-2 text-sm font-medium text-[var(--color-teks)] hover:bg-[var(--color-permukaan-halus)]"
            >
              Masukkan Token Verifikasi
            </Link>
          </div>
        </Kartu>
      ) : null}

      {belumAktif2FA ? (
        <Kartu>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="min-w-0 space-y-1">
              <div className="flex items-center gap-2">
                <Lencana varian="peringatan">Wajib 2FA</Lencana>
                <p className="text-sm font-semibold text-[var(--color-teks)]">
                  Aktifkan Autentikasi Dua Langkah
                </p>
              </div>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                Akun Pemilik Kos dan Dev Admin diwajibkan menyalakan 2FA TOTP melalui halaman
                Profil.
              </p>
            </div>
            <Link
              to="/profil"
              className="inline-flex min-h-11 items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
            >
              Aktifkan 2FA Sekarang
            </Link>
          </div>
        </Kartu>
      ) : null}

      {/* Status Onboarding Pemilik Kos (sumber data nyata GET /api/v1/onboarding/owner) */}
      <Kartu
        judul="Pendaftaran Pemilik Kos"
        subjudul={
          punyaWorkspaceKelola
            ? "Status pengajuan properti dan akses pengelolaan Anda."
            : "Dari akun yang sama, ajukan verifikasi properti untuk membuka mode Pemilik Kos."
        }
        aksi={infoStatus ? <Lencana varian={infoStatus.varian}>{infoStatus.label}</Lencana> : null}
      >
        {queryOnboarding.isPending ? (
          <p className="text-sm text-[var(--color-teks-sekunder)]">
            Memeriksa status pendaftaran pemilik kos...
          </p>
        ) : queryOnboarding.isError ? (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-sm text-[var(--color-bahaya)]">
              {pesanGalatAman(queryOnboarding.error)}
            </p>
            <Tombol varian="sekunder" onClick={() => void queryOnboarding.refetch()}>
              Muat Ulang
            </Tombol>
          </div>
        ) : pengajuan ? (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="min-w-0 space-y-1">
              <p className="text-sm font-medium text-[var(--color-teks)]">
                {pengajuan.nama_properti || "Draf Properti Kos"}
              </p>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                Perkiraan kapasitas: {pengajuan.perkiraan_kamar} kamar &middot;{" "}
                {pengajuan.dokumen.length} dokumen terunggah
              </p>
            </div>
            <Link
              to="/daftar-pemilik"
              className="inline-flex min-h-11 items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-[var(--color-marun-hover)]"
            >
              {pengajuan.status === "draf" || pengajuan.status === "perlu_revisi"
                ? "Lanjutkan Pengajuan"
                : "Lihat Status Pengajuan"}
            </Link>
          </div>
        ) : (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="max-w-2xl text-sm text-[var(--color-teks-sekunder)]">
              Belum ada pengajuan pemilik kos. Siapkan pas foto, KTP, foto depan bangunan, dan bukti
              kepemilikan atau kuasa kelola.
            </p>
            <div className="flex flex-wrap gap-2">
              <Link
                to="/daftar-pemilik"
                className="inline-flex min-h-11 items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-[var(--color-marun-hover)]"
              >
                Daftar sebagai Pemilik Kos
              </Link>
              <Link
                to="/undangan"
                className="inline-flex min-h-11 items-center justify-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-4 py-2 text-sm font-medium text-[var(--color-teks)] hover:bg-[var(--color-permukaan-halus)]"
              >
                Aktivasi Undangan
              </Link>
            </div>
          </div>
        )}
      </Kartu>

      {/* Ringkasan nyata 2 kolom */}
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <Kartu judul="Ringkasan Akun &amp; Keamanan">
          <dl className="space-y-2.5 text-sm">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <dt className="text-[var(--color-teks-sekunder)]">Verifikasi email</dt>
              <dd>
                <Lencana varian={sesi?.pengguna.emailTerverifikasi ? "sukses" : "peringatan"}>
                  {sesi?.pengguna.emailTerverifikasi ? "Terverifikasi" : "Belum verifikasi"}
                </Lencana>
              </dd>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <dt className="text-[var(--color-teks-sekunder)]">Keamanan 2FA TOTP</dt>
              <dd>
                <Lencana varian={sesi?.pengguna.totpAktif ? "sukses" : "netral"}>
                  {sesi?.pengguna.totpAktif ? "Aktif" : "Belum aktif"}
                </Lencana>
              </dd>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <dt className="text-[var(--color-teks-sekunder)]">Workspace terhubung</dt>
              <dd className="font-medium tabular-nums text-[var(--color-teks)]">
                {sesi?.keanggotaan?.length ?? 0}
              </dd>
            </div>
          </dl>
        </Kartu>

        <Kartu judul="Status Koneksi Layanan">
          {queryKesiapan.isPending ? (
            <p className="text-sm text-[var(--color-teks-sekunder)]">Memeriksa koneksi API...</p>
          ) : queryKesiapan.isError ? (
            <div className="space-y-2">
              <Lencana varian="bahaya">Terputus</Lencana>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                {pesanGalatAman(queryKesiapan.error)}
              </p>
              <Tombol varian="sekunder" onClick={() => void queryKesiapan.refetch()}>
                Coba lagi
              </Tombol>
            </div>
          ) : (
            <div className="space-y-2">
              <div className="flex flex-wrap items-center gap-2">
                <Lencana varian="sukses">
                  API {queryKesiapan.data.health.status.toUpperCase()}
                </Lencana>
                <Lencana varian="emas">DB: {queryKesiapan.data.ready.database}</Lencana>
              </div>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                Modul kamar, kontrak, tagihan, dan kas dibuka pada fase pembangunan berikutnya.
              </p>
            </div>
          )}
        </Kartu>
      </div>
    </div>
  );
}
