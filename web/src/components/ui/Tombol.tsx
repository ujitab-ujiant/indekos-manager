import type { ButtonHTMLAttributes, ReactNode } from "react";

export type VarianTombol = "utama" | "sekunder" | "halus" | "bahaya";

export interface TombolProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  varian?: VarianTombol;
  memuat?: boolean;
  teksMemuat?: string;
  penuh?: boolean;
  stickyMobile?: boolean;
  children: ReactNode;
}

const gayaVarian: Record<VarianTombol, string> = {
  utama:
    "bg-[var(--color-marun)] text-white hover:bg-[var(--color-marun-hover)] active:bg-[#52101e] active:translate-y-px border border-transparent",
  sekunder:
    "bg-[var(--color-permukaan)] text-[var(--color-teks)] border border-[var(--color-garis-tegas)] hover:bg-[var(--color-permukaan-halus)] active:bg-[var(--color-garis)] active:translate-y-px",
  halus:
    "bg-transparent text-[var(--color-teks-sekunder)] border border-transparent hover:bg-[var(--color-permukaan-halus)] hover:text-[var(--color-teks)] active:bg-[var(--color-garis)] active:translate-y-px",
  bahaya:
    "bg-[var(--color-bahaya)] text-white border border-transparent hover:bg-[#991b1b] active:bg-[#7f1d1d] active:translate-y-px",
};

export function Tombol({
  varian = "utama",
  memuat = false,
  teksMemuat = "Memproses...",
  penuh = false,
  stickyMobile = false,
  disabled,
  type = "button",
  className = "",
  children,
  ...rest
}: TombolProps) {
  const nonaktif = Boolean(disabled || memuat);

  return (
    <button
      type={type}
      disabled={nonaktif}
      aria-busy={memuat || undefined}
      className={[
        "inline-flex min-h-11 min-w-11 items-center justify-center gap-2 rounded-lg px-4 py-2.5 text-sm font-medium transition-colors",
        "disabled:cursor-not-allowed disabled:opacity-60",
        gayaVarian[varian],
        penuh ? "w-full" : "",
        stickyMobile
          ? "sticky bottom-[calc(4.5rem+env(safe-area-inset-bottom,0px))] z-10 shadow-sm lg:static lg:shadow-none"
          : "",
        className,
      ]
        .filter(Boolean)
        .join(" ")}
      {...rest}
    >
      {memuat ? teksMemuat : children}
    </button>
  );
}
