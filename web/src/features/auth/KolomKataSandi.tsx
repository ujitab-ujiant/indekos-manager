import { forwardRef, useId, useState, type InputHTMLAttributes } from "react";

export interface KolomKataSandiProps extends Omit<InputHTMLAttributes<HTMLInputElement>, "type"> {
  label: string;
  petunjuk?: string;
  galat?: string;
}

/**
 * Input kata sandi dengan tombol tampilkan/sembunyikan yang mematuhi
 * modern-web-guidance: tidak memblokir paste dan memiliki target sentuh >= 44px.
 */
export const KolomKataSandi = forwardRef<HTMLInputElement, KolomKataSandiProps>(
  function KolomKataSandi({ label, petunjuk, galat, id, className = "", required, ...rest }, ref) {
    const [tampil, setTampil] = useState(false);
    const autoId = useId();
    const inputId = id ?? `sandi-${autoId}`;
    const hintId = petunjuk ? `${inputId}-hint` : undefined;
    const errId = `${inputId}-err`;

    const describedBy = [hintId, galat ? errId : undefined].filter(Boolean).join(" ") || undefined;

    return (
      <div className="flex flex-col gap-1.5">
        <label htmlFor={inputId} className="text-sm font-medium text-[var(--color-teks)]">
          {label}
          {required ? (
            <span aria-hidden="true" className="ml-1 text-[var(--color-bahaya)]">
              *
            </span>
          ) : null}
        </label>

        {petunjuk ? (
          <span id={hintId} className="text-xs text-[var(--color-teks-sekunder)]">
            {petunjuk}
          </span>
        ) : null}

        <div className="flex items-stretch gap-2">
          <input
            ref={ref}
            id={inputId}
            type={tampil ? "text" : "password"}
            required={required}
            spellCheck={false}
            aria-invalid={galat ? "true" : "false"}
            aria-describedby={describedBy}
            className={[
              "isian-input min-h-11 min-w-0 flex-1 rounded-lg border bg-[var(--color-permukaan)] px-3.5 py-2.5 text-base text-[var(--color-teks)] transition-colors",
              "placeholder:text-[var(--color-teks-redup)]",
              galat
                ? "user-invalid-fallback border-[var(--color-bahaya)] bg-[var(--color-bahaya-lembut)]"
                : "border-[var(--color-garis-tegas)] hover:border-[var(--color-teks-redup)]",
              className,
            ]
              .filter(Boolean)
              .join(" ")}
            {...rest}
          />
          <button
            type="button"
            onClick={() => setTampil((prev) => !prev)}
            aria-pressed={tampil}
            aria-label={tampil ? "Sembunyikan kata sandi" : "Tampilkan kata sandi"}
            className="inline-flex min-h-11 min-w-11 shrink-0 items-center justify-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-3 text-xs font-medium text-[var(--color-teks-sekunder)] transition-colors hover:bg-[var(--color-permukaan-halus)] hover:text-[var(--color-teks)]"
          >
            {tampil ? "Tutup" : "Lihat"}
          </button>
        </div>

        {galat ? (
          <p
            id={errId}
            role="alert"
            className="flex items-start gap-1.5 text-xs font-medium text-[var(--color-bahaya)]"
          >
            <span role="img" aria-label="Galat">
              !
            </span>
            <span>{galat}</span>
          </p>
        ) : null}
      </div>
    );
  },
);
