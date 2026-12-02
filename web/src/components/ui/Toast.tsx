import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";

export type JenisToast = "info" | "sukses" | "galat";

export interface PesanToast {
  id: string;
  teks: string;
  jenis: JenisToast;
}

interface ToastContextValue {
  tampilkan: (teks: string, jenis?: JenisToast) => void;
  tutup: (id: string) => void;
}

const ToastContext = createContext<ToastContextValue | null>(null);

const gayaToast: Record<JenisToast, string> = {
  info: "border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] text-[var(--color-teks)]",
  sukses: "border-emerald-200 bg-[var(--color-sukses-lembut)] text-[var(--color-sukses)]",
  galat: "border-red-200 bg-[var(--color-bahaya-lembut)] text-[var(--color-bahaya)]",
};

export function ToastProvider({ children }: { children: ReactNode }) {
  const [daftar, setDaftar] = useState<PesanToast[]>([]);
  const [pengumuman, setPengumuman] = useState("");
  const pemicuSebelumnya = useRef<HTMLElement | null>(null);

  const tutup = useCallback((id: string) => {
    setDaftar((prev) => {
      const sisa = prev.filter((item) => item.id !== id);
      if (sisa.length === 0 && pemicuSebelumnya.current) {
        pemicuSebelumnya.current.focus();
        pemicuSebelumnya.current = null;
      }
      return sisa;
    });
  }, []);

  const tampilkan = useCallback(
    (teks: string, jenis: JenisToast = "info") => {
      if (typeof document !== "undefined" && document.activeElement instanceof HTMLElement) {
        pemicuSebelumnya.current = document.activeElement;
      }
      const id =
        typeof crypto !== "undefined" && typeof crypto.randomUUID === "function"
          ? crypto.randomUUID()
          : `${Date.now()}-${Math.random()}`;
      setDaftar((prev) => [...prev.slice(-2), { id, teks, jenis }]);
      setPengumuman(teks);
      window.setTimeout(() => tutup(id), 5000);
    },
    [tutup],
  );

  const nilai = useMemo(() => ({ tampilkan, tutup }), [tampilkan, tutup]);

  return (
    <ToastContext.Provider value={nilai}>
      {children}
      {/* Satu region notifikasi yang konsisten dan live region sopan tanpa mencuri fokus */}
      <div className="visually-hidden" aria-live="polite" aria-atomic="true">
        {pengumuman}
      </div>
      <div
        role="region"
        aria-label="Notifikasi"
        className="pointer-events-none fixed right-4 bottom-[calc(5rem+env(safe-area-inset-bottom,0px))] left-4 z-40 flex flex-col items-end gap-2 lg:bottom-5 lg:left-auto lg:w-96"
      >
        {daftar.map((item) => (
          <div
            key={item.id}
            className={`pointer-events-auto flex w-full items-center justify-between gap-3 rounded-xl border px-4 py-3 text-sm shadow-md ${gayaToast[item.jenis]}`}
          >
            <p className="min-w-0 font-medium">{item.teks}</p>
            <button
              type="button"
              onClick={() => tutup(item.id)}
              aria-label="Tutup notifikasi"
              className="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-lg hover:bg-black/5"
            >
              <span aria-hidden="true">&times;</span>
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext);
  if (!ctx) {
    throw new Error("useToast harus dipakai di dalam ToastProvider");
  }
  return ctx;
}
