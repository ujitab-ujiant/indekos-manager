import type { ReactNode } from "react";

export type VarianLencana = "netral" | "marun" | "emas" | "sukses" | "peringatan" | "bahaya";

const gayaLencana: Record<VarianLencana, string> = {
  netral:
    "bg-[var(--color-permukaan-halus)] text-[var(--color-teks-sekunder)] border-[var(--color-garis)]",
  marun:
    "bg-[var(--color-marun-lembut)] text-[var(--color-marun)] border-[var(--color-marun-garis)]",
  emas: "bg-[var(--color-emas-lembut)] text-[var(--color-emas)] border-[var(--color-emas-garis)]",
  sukses: "bg-[var(--color-sukses-lembut)] text-[var(--color-sukses)] border-emerald-200",
  peringatan: "bg-[var(--color-peringatan-lembut)] text-[var(--color-peringatan)] border-amber-200",
  bahaya: "bg-[var(--color-bahaya-lembut)] text-[var(--color-bahaya)] border-red-200",
};

export function Lencana({
  varian = "netral",
  children,
}: {
  varian?: VarianLencana;
  children: ReactNode;
}) {
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${gayaLencana[varian]}`}
    >
      {children}
    </span>
  );
}
