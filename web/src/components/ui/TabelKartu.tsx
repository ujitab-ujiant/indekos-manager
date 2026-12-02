import { useId, type ReactNode } from "react";

export interface KolomTabel<T> {
  kunci: string;
  judul: string;
  angka?: boolean;
  render: (baris: T) => ReactNode;
}

export interface TabelKartuProps<T> {
  keterangan: string;
  data: readonly T[];
  ambilKunci: (baris: T) => string;
  kolomUtama: KolomTabel<T>;
  kolomLain: readonly KolomTabel<T>[];
  kosong?: ReactNode;
}

/**
 * Tabel responsif berbasis @container query:
 * - di wadah >= 600px tampil sebagai <table> semantik;
 * - di wadah < 600px otomatis berubah menjadi daftar kartu bertumpuk tanpa gulir horizontal.
 */
export function TabelKartu<T>({
  keterangan,
  data,
  ambilKunci,
  kolomUtama,
  kolomLain,
  kosong,
}: TabelKartuProps<T>) {
  const captionId = useId();

  if (data.length === 0) {
    return <>{kosong ?? null}</>;
  }

  return (
    <div
      tabIndex={0}
      role="region"
      aria-labelledby={captionId}
      className="wadah-tabel rounded-xl border border-[var(--color-garis)] bg-[var(--color-permukaan)]"
    >
      <table className="tabel-adaptif text-left text-sm">
        <caption id={captionId} className="visually-hidden">
          {keterangan}
        </caption>
        <thead className="bg-[var(--color-permukaan-halus)] text-xs font-semibold uppercase tracking-wide text-[var(--color-teks-sekunder)]">
          <tr>
            <th scope="col" className="border-b border-[var(--color-garis)] px-4 py-3">
              {kolomUtama.judul}
            </th>
            {kolomLain.map((k) => (
              <th
                key={k.kunci}
                scope="col"
                className={`border-b border-[var(--color-garis)] px-4 py-3 ${k.angka ? "text-right" : ""}`}
              >
                {k.judul}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-[var(--color-garis)]">
          {data.map((baris) => (
            <tr key={ambilKunci(baris)} className="hover:bg-[var(--color-latar)]">
              <th scope="row" className="px-4 py-3 font-medium text-[var(--color-teks)]">
                {kolomUtama.render(baris)}
              </th>
              {kolomLain.map((k) => (
                <td
                  key={k.kunci}
                  data-label={k.judul}
                  className={`px-4 py-3 text-[var(--color-teks-sekunder)] ${k.angka ? "tabular-nums text-right" : ""}`}
                >
                  {k.render(baris)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
