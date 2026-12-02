import { PemilihMode } from "@/components/layout/PemilihMode";
import { Kartu } from "@/components/ui/Kartu";
import { Lencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { useAuth } from "@/features/auth/authContext";
import { useIzin } from "@/lib/izin";

export function HalamanProfil() {
  const { sesi, modeAktif, keluar } = useAuth();
  const { izin } = useIzin();

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-[var(--color-teks)] sm:text-2xl">
          Profil &amp; Mode Akses
        </h1>
        <p className="mt-1 text-sm text-[var(--color-teks-sekunder)]">
          Beralih konteks antara Pengguna, Pemilik, atau Staf tanpa keluar sesi.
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
                <dd className="font-medium text-[var(--color-teks)]">{sesi.pengguna.email}</dd>
              </div>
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
              <Tombol varian="sekunder" onClick={keluar}>
                Keluar sesi
              </Tombol>
            </div>
          </div>
        </Kartu>
      </div>
    </div>
  );
}
