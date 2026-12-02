import { forwardRef, useId, type InputHTMLAttributes } from "react";

export interface KolomIsianProps extends InputHTMLAttributes<HTMLInputElement> {
  label: string;
  petunjuk?: string;
  galat?: string;
}

/**
 * Input satu kolom mobile-first. Petunjuk ditempatkan di atas input agar
 * tidak tertutup keyboard HP atau popover autofill, sesuai modern-web-guidance.
 */
export const KolomIsian = forwardRef<HTMLInputElement, KolomIsianProps>(function KolomIsian(
  { label, petunjuk, galat, id, className = "", required, ...rest },
  ref,
) {
  const autoId = useId();
  const inputId = id ?? `isian-${autoId}`;
  const hintId = petunjuk ? `${inputId}-hint` : undefined;
  const errId = `${inputId}-err`;

  // Hanya masukkan errId ke aria-describedby saat galat aktif.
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

      <input
        ref={ref}
        id={inputId}
        required={required}
        aria-invalid={galat ? "true" : "false"}
        aria-describedby={describedBy}
        className={[
          "isian-input min-h-11 w-full rounded-lg border bg-[var(--color-permukaan)] px-3.5 py-2.5 text-base text-[var(--color-teks)] transition-colors",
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
});
