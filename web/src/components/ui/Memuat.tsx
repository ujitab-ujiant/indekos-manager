export function Memuat({ keterangan = "Memuat data..." }: { keterangan?: string }) {
  return (
    <div
      role="status"
      aria-live="polite"
      className="flex min-h-32 flex-col items-center justify-center gap-3 rounded-xl border border-[var(--color-garis)] bg-[var(--color-permukaan)] p-6 text-sm text-[var(--color-teks-sekunder)]"
    >
      <span
        aria-hidden="true"
        className="h-6 w-6 animate-spin rounded-full border-2 border-[var(--color-garis-tegas)] border-t-[var(--color-marun)]"
      />
      <span>{keterangan}</span>
    </div>
  );
}
