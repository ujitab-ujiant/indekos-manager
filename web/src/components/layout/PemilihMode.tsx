import { useId } from "react";
import { useAuth } from "@/features/auth/authContext";

/**
 * Pemilih mode konteks aktif (Pengguna / Pemilik / Staf) tanpa logout.
 * Mengikuti spesifikasi bagian 19.3.
 */
export function PemilihMode({ ringkas = false }: { ringkas?: boolean }) {
  const { sesi, modeAktif, pilihMode } = useAuth();
  const selectId = useId();

  if (!sesi || !modeAktif) return null;

  return (
    <div className="flex flex-col gap-1">
      <label
        htmlFor={selectId}
        className={
          ringkas
            ? "visually-hidden"
            : "text-xs font-medium uppercase tracking-wide text-[var(--color-teks-sekunder)]"
        }
      >
        Mode aktif
      </label>
      <select
        id={selectId}
        value={modeAktif.id}
        onChange={(e) => pilihMode(e.target.value)}
        className="min-h-11 w-full rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-3 py-2 text-sm font-medium text-[var(--color-teks)]"
      >
        {sesi.daftarMode.map((m) => (
          <option key={m.id} value={m.id}>
            {m.label}
          </option>
        ))}
      </select>
      {!ringkas ? (
        <span className="text-xs text-[var(--color-teks-sekunder)]">{modeAktif.sublabel}</span>
      ) : null}
    </div>
  );
}
