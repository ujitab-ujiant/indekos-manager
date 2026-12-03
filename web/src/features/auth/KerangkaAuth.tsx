import type { ReactNode } from "react";
import { Link } from "react-router-dom";
import { Kartu } from "@/components/ui/Kartu";
import { usePlatformConfig } from "@/features/platform/usePlatformConfig";

export interface KerangkaAuthProps {
  judul: string;
  subjudul?: string;
  tampilCatatanWajib?: boolean;
  kaki?: ReactNode;
  children: ReactNode;
}

/**
 * Kerangka halaman autentikasi satu kolom yang ringkas, mudah discale
 * pada zoom peramban hingga 150% tanpa gulir horizontal.
 */
export function KerangkaAuth({
  judul,
  subjudul,
  tampilCatatanWajib = true,
  kaki,
  children,
}: KerangkaAuthProps) {
  const { config } = usePlatformConfig();
  const namaMerek = config.branding.nama || import.meta.env.VITE_APP_BRAND_NAME || "Indekos";
  const logoUrl =
    config.branding.logo_url || import.meta.env.VITE_APP_LOGO_URL || "/brand/logo-mark.png";

  return (
    <main
      id="konten-utama"
      className="flex min-h-dvh flex-col items-center justify-center bg-[var(--color-latar)] px-4 py-8"
    >
      <div className="w-full max-w-md space-y-5">
        <div className="text-center">
          <Link
            to="/"
            className="mb-3 inline-flex min-h-11 items-center gap-2.5 rounded-xl border border-[var(--color-garis)] bg-[var(--color-permukaan)] px-3.5 py-2 transition-colors hover:bg-[var(--color-permukaan-halus)] active:translate-y-px"
          >
            <img
              src={logoUrl}
              alt=""
              width={28}
              height={28}
              decoding="async"
              className="h-7 w-7 shrink-0 object-contain"
            />
            <span className="font-display text-sm font-semibold text-[var(--color-teks)]">
              {namaMerek}
            </span>
          </Link>
          <h1 className="font-display text-[clamp(1.5rem,1.25rem+1vw,1.875rem)] font-semibold tracking-tight text-[var(--color-teks)]">
            {judul}
          </h1>
          {subjudul ? (
            <p className="mt-1.5 text-sm text-[var(--color-teks-sekunder)]">{subjudul}</p>
          ) : null}
        </div>

        <Kartu>
          {tampilCatatanWajib ? (
            <p className="mb-4 text-xs text-[var(--color-teks-sekunder)]">
              Kolom bertanda{" "}
              <span aria-hidden="true" className="font-semibold text-[var(--color-bahaya)]">
                *
              </span>{" "}
              wajib diisi.
            </p>
          ) : null}
          {children}
        </Kartu>

        {kaki ? (
          <div className="text-center text-sm text-[var(--color-teks-sekunder)]">{kaki}</div>
        ) : null}
      </div>
    </main>
  );
}
