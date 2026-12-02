import type { ReactNode } from "react";

export function TampilanKosong({
  judul,
  keterangan,
  aksi,
}: {
  judul: string;
  keterangan: string;
  aksi?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center justify-center rounded-xl border border-dashed border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-6 py-10 text-center">
      <h3 className="text-base font-semibold text-[var(--color-teks)]">{judul}</h3>
      <p className="mt-1 max-w-md text-sm text-[var(--color-teks-sekunder)]">{keterangan}</p>
      {aksi ? <div className="mt-4">{aksi}</div> : null}
    </div>
  );
}
