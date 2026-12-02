import { useEffect, useId, useRef, type ReactNode } from "react";

export interface DialogProps {
  terbuka: boolean;
  onTutup: () => void;
  judul: string;
  children: ReactNode;
}

/**
 * Dialog modal menggunakan elemen <dialog> native:
 * - selalu dibuka via showModal() (top layer, focus trap, Esc);
 * - mendukung light-dismiss via closedby="any" + fallback cek koordinat backdrop
 *   untuk peramban yang belum mendukung closedBy.
 */
export function Dialog({ terbuka, onTutup, judul, children }: DialogProps) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();

  useEffect(() => {
    const el = ref.current;
    if (!el) return;
    if (terbuka && !el.open) {
      el.showModal();
    } else if (!terbuka && el.open) {
      el.close();
    }
  }, [terbuka]);

  useEffect(() => {
    const el = ref.current;
    if (!el) return;

    const handleClose = () => onTutup();
    el.addEventListener("close", handleClose);

    // Fallback light-dismiss bila peramban belum mendukung closedBy.
    const dukungClosedBy = "closedBy" in HTMLDialogElement.prototype;
    const handleBackdropClick = (event: MouseEvent) => {
      if (event.target !== el) return;
      const rect = el.getBoundingClientRect();
      const diDalamKonten =
        rect.top <= event.clientY &&
        event.clientY <= rect.top + rect.height &&
        rect.left <= event.clientX &&
        event.clientX <= rect.left + rect.width;
      if (!diDalamKonten) {
        el.close();
      }
    };

    if (!dukungClosedBy) {
      el.addEventListener("click", handleBackdropClick);
    }

    return () => {
      el.removeEventListener("close", handleClose);
      if (!dukungClosedBy) {
        el.removeEventListener("click", handleBackdropClick);
      }
    };
  }, [onTutup]);

  const attrTambahan = { closedby: "any" } as Record<string, string>;

  return (
    <dialog ref={ref} aria-labelledby={titleId} className="indekos-dialog" {...attrTambahan}>
      <div className="flex items-center justify-between gap-3 border-b border-[var(--color-garis)] px-5 py-3.5">
        <h2 id={titleId} className="text-base font-semibold text-[var(--color-teks)]">
          {judul}
        </h2>
        <button
          type="button"
          onClick={onTutup}
          aria-label="Tutup dialog"
          className="inline-flex h-11 w-11 items-center justify-center rounded-lg text-[var(--color-teks-sekunder)] hover:bg-[var(--color-permukaan-halus)]"
        >
          <span aria-hidden="true" className="text-lg leading-none">
            &times;
          </span>
        </button>
      </div>
      <div className="p-5">{children}</div>
    </dialog>
  );
}
