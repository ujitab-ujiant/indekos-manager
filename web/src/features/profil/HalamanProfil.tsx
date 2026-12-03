import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { PemilihMode } from "@/components/layout/PemilihMode";
import { Kartu } from "@/components/ui/Kartu";
import { Lencana, type VarianLencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { useAuth } from "@/features/auth/authContext";
import { unwrapApi } from "@/lib/api/client";
import { ApiError } from "@/lib/api/errors";
import { useIzin } from "@/lib/izin";
import { BagianKeamanan2FA } from "./BagianKeamanan2FA";
import { BagianPerangkatSesi } from "./BagianPerangkatSesi";

const STATUS_PENGAJUAN: Record<string, { label: string; varian: VarianLencana }> = {
  draf: { label: "Draf Belum Dikirim", varian: "netral" },
  menunggu_review: { label: "Menunggu Review", varian: "emas" },
  sedang_ditinjau: { label: "Sedang Ditinjau", varian: "emas" },
  perlu_revisi: { label: "Perlu Revisi", varian: "peringatan" },
  ditolak: { label: "Ditolak", varian: "bahaya" },
  disetujui: { label: "Disetujui", varian: "sukses" },
};

export function HalamanProfil() {
  const { api, sesi, modeAktif, keluar } = useAuth();
  const { izin } = useIzin();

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

  const pengajuan = queryOnboarding.data;
  const infoStatus = pengajuan ? STATUS_PENGAJUAN[pengajuan.status] : null;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-[var(--color-teks)] sm:text-2xl">
          Profil, Keamanan &amp; Mode Akses
        </h1>
        <p className="mt-1 text-sm text-[var(--color-teks-sekunder)]">
          Kelola konteks akses, aktifkan 2FA TOTP, pantau perangkat masuk, dan ajukan properti kos.
        </p>
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <Kartu judul="Informasi Akun">
          {sesi ? (
            <dl className="space-y-3 text-sm">
              <div>
                <dt className="text-xs text-[var(--color-teks-sekunder)]">Nama</dt>
                <dd className="font-medium text-[var(--color-teks)]">{sesi.pengguna.nama}</dd>
              </div>
              <div>
                <dt className="text-xs text-[var(--color-teks-sekunder)]">Email</dt>
                <dd className="flex flex-wrap items-center gap-2 font-medium text-[var(--color-teks)]">
                  <span>{sesi.pengguna.email}</span>
                  <Lencana varian={sesi.pengguna.emailTerverifikasi ? "sukses" : "peringatan"}>
                    {sesi.pengguna.emailTerverifikasi ? "Terverifikasi" : "Belum Verifikasi"}
                  </Lencana>
                </dd>
              </div>
              {sesi.pengguna.peranPlatform ? (
                <div>
                  <dt className="text-xs text-[var(--color-teks-sekunder)]">Peran Platform</dt>
                  <dd className="mt-1">
                    <Lencana varian="emas">{sesi.pengguna.peranPlatform}</Lencana>
                  </dd>
                </div>
              ) : null}
              <div>
                <dt className="text-xs text-[var(--color-teks-sekunder)]">Mode Aktif</dt>
                <dd className="mt-1">
                  <Lencana varian="marun">{modeAktif?.label ?? "-"}</Lencana>
                </dd>
              </div>
            </dl>
          ) : null}
        </Kartu>

        <Kartu judul="Pemilih Mode">
          <div className="space-y-4">
            <PemilihMode />
            <div>
              <p className="mb-2 text-xs font-medium uppercase tracking-wide text-[var(--color-teks-sekunder)]">
                Izin aktif pada mode ini
              </p>
              {izin.size === 0 ? (
                <p className="text-xs text-[var(--color-teks-sekunder)]">
                  Mode Pengguna (tanpa izin manajemen properti).
                </p>
              ) : (
                <div className="flex flex-wrap gap-1.5">
                  {Array.from(izin).map((k) => (
                    <Lencana key={k}>{k}</Lencana>
                  ))}
                </div>
              )}
            </div>
            <div className="pt-2">
              <Tombol varian="sekunder" onClick={() => void keluar()}>
                Keluar Sesi
              </Tombol>
            </div>
          </div>
        </Kartu>
      </div>

      {/* Onboarding Pemilik Kos */}
      <Kartu
        judul="Pendaftaran Pemilik Kos"
        subjudul="Ajukan verifikasi properti untuk membuka workspace manajemen kamar & keuangan."
        aksi={infoStatus ? <Lencana varian={infoStatus.varian}>{infoStatus.label}</Lencana> : null}
      >
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="max-w-2xl text-sm text-[var(--color-teks-sekunder)]">
            {pengajuan
              ? `Properti: ${pengajuan.nama_properti || "(belum diisi)"} (${pengajuan.perkiraan_kamar} perkiraan kamar).`
              : "Belum ada pengajuan pemilik kos. Siapkan foto diri, KTP, foto depan properti, dan bukti kepemilikan."}
          </p>
          <Link
            to="/daftar-pemilik"
            className="inline-flex min-h-11 items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-[var(--color-marun-hover)]"
          >
            {pengajuan ? "Lihat / Lanjutkan Pengajuan" : "Daftar sebagai Pemilik Kos"}
          </Link>
        </div>
      </Kartu>

      <BagianKeamanan2FA />

      <BagianPerangkatSesi />
    </div>
  );
}
