import type { ReactNode } from "react";
import { NavLink } from "react-router-dom";
import { useAuth } from "@/features/auth/authContext";
import { usePlatformConfig } from "@/features/platform/usePlatformConfig";
import { ambilMenuMode, type IkonMenu, type MenuItem } from "@/lib/menu";
import { PemilihMode } from "./PemilihMode";

function IkonNav({ jenis }: { jenis: IkonMenu }) {
  const cls = "h-5 w-5 shrink-0";
  switch (jenis) {
    case "beranda":
      return (
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth={1.8}
          className={cls}
          aria-hidden="true"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M3 10.5 12 3l9 7.5V20a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1v-9.5Z"
          />
        </svg>
      );
    case "kamar":
      return (
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth={1.8}
          className={cls}
          aria-hidden="true"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M4 20V6a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v14M2 20h20M8 9h2m4 0h2m-8 4h2m4 0h2"
          />
        </svg>
      );
    case "penghuni":
      return (
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth={1.8}
          className={cls}
          aria-hidden="true"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M16 19v-1a4 4 0 0 0-4-4H7a4 4 0 0 0-4 4v1m11-11a3 3 0 1 1-6 0 3 3 0 0 1 6 0Zm6 11v-1a3 3 0 0 0-2.5-2.96M16.5 5.1a3 3 0 0 1 0 5.8"
          />
        </svg>
      );
    case "keuangan":
      return (
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth={1.8}
          className={cls}
          aria-hidden="true"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M3 7.5A2.5 2.5 0 0 1 5.5 5h13A2.5 2.5 0 0 1 21 7.5v9a2.5 2.5 0 0 1-2.5 2.5h-13A2.5 2.5 0 0 1 3 16.5v-9Zm0 3h18M7 15h4"
          />
        </svg>
      );
    case "profil":
      return (
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth={1.8}
          className={cls}
          aria-hidden="true"
        >
          <path
            strokeLinecap="round"
            strokeLinejoin="round"
            d="M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8Zm-7 8a7 7 0 0 1 14 0"
          />
        </svg>
      );
  }
}

export function AppLayout({ children }: { children: ReactNode }) {
  const { sesi, modeAktif, izin } = useAuth();
  const { config } = usePlatformConfig();
  const namaMerek = config.branding.nama || import.meta.env.VITE_APP_BRAND_NAME || "Indekos";
  const logoUrl =
    config.branding.logo_url || import.meta.env.VITE_APP_LOGO_URL || "/brand/logo-mark.png";
  const sloganMerek = config.branding.slogan || "Manajemen Kos SaaS";

  const semuaMenu: MenuItem[] = modeAktif ? ambilMenuMode(modeAktif.tipe, izin) : [];
  const menuAktif = semuaMenu.filter((m) => !m.segeraHadir);
  const menuBottomBar = menuAktif.filter((m) => m.utamaDiHp).slice(0, 4);

  const grupOrder = Array.from(new Set(semuaMenu.map((m) => m.grup)));

  return (
    <div className="min-h-dvh bg-[var(--color-latar)] text-[var(--color-teks)] lg:flex">
      <a
        href="#konten-utama"
        className="visually-hidden fixed top-2 left-2 z-50 rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white"
      >
        Langsung ke konten utama
      </a>

      {/* Sidebar untuk layar desktop (>= 1024px) */}
      <aside className="hidden lg:flex lg:w-64 lg:shrink-0 lg:flex-col lg:border-r lg:border-[var(--color-garis)] lg:bg-[var(--color-permukaan)]">
        <div className="border-b border-[var(--color-garis)] px-5 py-4">
          <div className="flex items-center gap-2.5">
            <span className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-[var(--color-garis)] bg-white p-1">
              <img
                src={logoUrl}
                alt=""
                width={28}
                height={28}
                decoding="async"
                className="h-7 w-7 object-contain"
              />
            </span>
            <div className="min-w-0">
              <p className="font-display truncate text-sm font-semibold text-[var(--color-teks)]">
                {namaMerek}
              </p>
              <p className="truncate text-xs text-[var(--color-teks-sekunder)]">{sloganMerek}</p>
            </div>
          </div>
          <div className="mt-4">
            <PemilihMode />
          </div>
        </div>

        <nav aria-label="Navigasi utama" className="flex-1 space-y-5 overflow-y-auto px-3 py-4">
          {grupOrder.map((grup) => (
            <div key={grup}>
              <p className="mb-1.5 px-2.5 text-xs font-semibold text-[var(--color-teks-redup)]">
                {grup}
              </p>
              <ul className="space-y-1">
                {semuaMenu
                  .filter((m) => m.grup === grup)
                  .map((item) => (
                    <li key={item.kunci}>
                      {item.segeraHadir ? (
                        <div
                          aria-disabled="true"
                          className="flex min-h-11 items-center justify-between gap-2 rounded-lg px-3 py-2 text-sm text-[var(--color-teks-redup)]"
                        >
                          <span className="flex min-w-0 items-center gap-3">
                            <IkonNav jenis={item.ikon} />
                            <span className="truncate">{item.label}</span>
                          </span>
                          <span className="shrink-0 rounded-md border border-[var(--color-garis)] bg-[var(--color-latar)] px-1.5 py-0.5 text-[11px] font-medium">
                            Segera hadir
                          </span>
                        </div>
                      ) : (
                        <NavLink
                          to={item.path}
                          end={item.path === "/"}
                          className={({ isActive }) =>
                            [
                              "flex min-h-11 items-center gap-3 rounded-lg border-l-2 px-3 py-2 text-sm font-medium transition-colors",
                              isActive
                                ? "border-[var(--color-marun)] bg-[var(--color-marun-lembut)] text-[var(--color-marun)]"
                                : "border-transparent text-[var(--color-teks-sekunder)] hover:bg-[var(--color-permukaan-halus)] hover:text-[var(--color-teks)] active:bg-[var(--color-garis)]",
                            ].join(" ")
                          }
                        >
                          <IkonNav jenis={item.ikon} />
                          <span>{item.label}</span>
                        </NavLink>
                      )}
                    </li>
                  ))}
              </ul>
            </div>
          ))}
        </nav>

        {sesi ? (
          <div className="border-t border-[var(--color-garis)] px-4 py-3 text-xs text-[var(--color-teks-sekunder)]">
            <p className="truncate font-medium text-[var(--color-teks)]">{sesi.pengguna.nama}</p>
            <p className="truncate">{sesi.pengguna.email}</p>
          </div>
        ) : null}
      </aside>

      {/* Area Utama */}
      <div className="flex min-w-0 flex-1 flex-col">
        {/* Header HP (< 768px), Tablet (768px-1023px), dan Desktop (>= 1024px) */}
        <header className="sticky top-0 z-20 flex flex-wrap items-center justify-between gap-3 border-b border-[var(--color-garis)] bg-[var(--color-permukaan)] px-4 py-2.5 pt-[max(0.625rem,env(safe-area-inset-top,0px))] lg:px-8">
          <div className="flex min-w-0 items-center gap-2.5 lg:hidden">
            <span className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-lg border border-[var(--color-garis)] bg-white p-1">
              <img
                src={logoUrl}
                alt=""
                width={28}
                height={28}
                decoding="async"
                className="h-7 w-7 object-contain"
              />
            </span>
            <div className="min-w-0">
              <p className="font-display truncate text-sm font-semibold text-[var(--color-teks)]">
                {namaMerek}
              </p>
              {modeAktif ? (
                <p className="truncate text-xs text-[var(--color-teks-sekunder)] md:hidden">
                  {modeAktif.label}
                </p>
              ) : null}
            </div>
          </div>

          {/* Navigasi horizontal khusus Tablet (768px-1023px) agar tidak terperangkap di bottom bar */}
          <nav
            aria-label="Navigasi tablet"
            className="hidden flex-wrap items-center gap-1 md:flex lg:hidden"
          >
            {menuAktif.map((item) => (
              <NavLink
                key={item.kunci}
                to={item.path}
                end={item.path === "/"}
                className={({ isActive }) =>
                  [
                    "inline-flex min-h-11 items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition-colors",
                    isActive
                      ? "bg-[var(--color-marun-lembut)] text-[var(--color-marun)]"
                      : "text-[var(--color-teks-sekunder)] hover:bg-[var(--color-permukaan-halus)] hover:text-[var(--color-teks)]",
                  ].join(" ")
                }
              >
                <IkonNav jenis={item.ikon} />
                <span>{item.label}</span>
              </NavLink>
            ))}
          </nav>

          <div className="hidden lg:block">
            <p className="text-sm font-medium text-[var(--color-teks-sekunder)]">
              {modeAktif?.label ?? namaMerek}
            </p>
          </div>

          <div className="flex items-center gap-2">
            <div className="hidden w-48 md:block lg:hidden">
              <PemilihMode ringkas />
            </div>
            <NavLink
              to="/profil"
              className="inline-flex min-h-11 items-center gap-2 rounded-lg border border-[var(--color-garis-tegas)] px-3 py-1.5 text-xs font-medium text-[var(--color-teks)] transition-colors hover:bg-[var(--color-permukaan-halus)] active:bg-[var(--color-garis)] md:hidden lg:inline-flex"
            >
              <IkonNav jenis="profil" />
              <span>Profil</span>
            </NavLink>
          </div>
        </header>

        <main
          id="konten-utama"
          className="mx-auto w-full max-w-6xl flex-1 px-4 py-5 pb-24 sm:px-6 md:pb-8 lg:px-8 lg:py-7"
        >
          {children}
        </main>
      </div>

      {/* Bottom Bar khusus HP (< 768px) */}
      <nav
        aria-label="Navigasi bawah"
        className="fixed inset-x-0 bottom-0 z-30 border-t border-[var(--color-garis)] bg-[var(--color-permukaan)] px-1 pt-1 pb-[max(0.375rem,env(safe-area-inset-bottom,0px))] md:hidden"
      >
        <ul className="mx-auto flex max-w-md items-stretch justify-around gap-1">
          {menuBottomBar.map((item) => (
            <li key={item.kunci} className="min-w-0 flex-1">
              <NavLink
                to={item.path}
                end={item.path === "/"}
                className={({ isActive }) =>
                  [
                    "flex min-h-11 flex-col items-center justify-center gap-0.5 rounded-lg px-1 py-1.5 text-[11px] font-medium transition-colors",
                    isActive
                      ? "bg-[var(--color-marun-lembut)] text-[var(--color-marun)]"
                      : "text-[var(--color-teks-sekunder)] hover:bg-[var(--color-permukaan-halus)]",
                  ].join(" ")
                }
              >
                <IkonNav jenis={item.ikon} />
                <span className="max-w-full truncate">{item.label}</span>
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
    </div>
  );
}
