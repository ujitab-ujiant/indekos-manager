import { lazy, Suspense } from "react";
import { Link, Outlet, Route, Routes } from "react-router-dom";
import { AppLayout } from "@/components/layout/AppLayout";
import { Memuat } from "@/components/ui/Memuat";
import { TampilanKosong } from "@/components/ui/TampilanKosong";
import { HalamanMasuk } from "@/features/auth/HalamanMasuk";
import { RuteTerlindungi } from "@/features/auth/RuteTerlindungi";

const HalamanBeranda = lazy(() =>
  import("@/features/beranda/HalamanBeranda").then((m) => ({ default: m.HalamanBeranda })),
);
const HalamanProfil = lazy(() =>
  import("@/features/profil/HalamanProfil").then((m) => ({ default: m.HalamanProfil })),
);

function ShellTerlindungi() {
  return (
    <RuteTerlindungi>
      <AppLayout>
        <Suspense fallback={<Memuat keterangan="Memuat layar..." />}>
          <Outlet />
        </Suspense>
      </AppLayout>
    </RuteTerlindungi>
  );
}

function HalamanBelumTersedia() {
  return (
    <TampilanKosong
      judul="Layar belum tersedia pada fase W0"
      keterangan="Menu ini disiapkan sebagai bagian dari kerangka navigasi dan akan diisi pada fase berikutnya."
      aksi={
        <Link
          to="/"
          className="inline-flex min-h-11 items-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-4 py-2 text-sm font-medium text-[var(--color-teks)] hover:bg-[var(--color-permukaan-halus)]"
        >
          Kembali ke Beranda
        </Link>
      }
    />
  );
}

export function AppRouter() {
  return (
    <Routes>
      <Route path="/masuk" element={<HalamanMasuk />} />
      <Route element={<ShellTerlindungi />}>
        <Route path="/" element={<HalamanBeranda />} />
        <Route path="/profil" element={<HalamanProfil />} />
        <Route path="*" element={<HalamanBelumTersedia />} />
      </Route>
    </Routes>
  );
}
