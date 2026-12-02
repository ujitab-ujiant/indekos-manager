import type { HTMLAttributes, ReactNode } from "react";

export interface KartuProps extends HTMLAttributes<HTMLDivElement> {
  judul?: string;
  subjudul?: string;
  aksi?: ReactNode;
  children: ReactNode;
}

export function Kartu({ judul, subjudul, aksi, className = "", children, ...rest }: KartuProps) {
  return (
    <section
      className={[
        "wadah-kartu rounded-xl border border-[var(--color-garis)] bg-[var(--color-permukaan)] p-4 sm:p-5",
        className,
      ]
        .filter(Boolean)
        .join(" ")}
      {...rest}
    >
      {judul || aksi ? (
        <header className="mb-3 flex flex-wrap items-start justify-between gap-2 border-b border-[var(--color-garis)] pb-3">
          <div className="min-w-0">
            {judul ? (
              <h2 className="text-base font-semibold text-[var(--color-teks)]">{judul}</h2>
            ) : null}
            {subjudul ? (
              <p className="mt-0.5 text-xs text-[var(--color-teks-sekunder)]">{subjudul}</p>
            ) : null}
          </div>
          {aksi ? <div className="shrink-0">{aksi}</div> : null}
        </header>
      ) : null}
      {children}
    </section>
  );
}
