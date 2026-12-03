import { lazy, Suspense } from "react";
import { Link, Outlet, Route, Routes } from "react-router-dom";
import { AppLayout } from "@/components/layout/AppLayout";
import { Memuat } from "@/components/ui/Memuat";
import { TampilanKosong } from "@/components/ui/TampilanKosong";
import { useAuth } from "@/features/auth/authContext";
import { HalamanMasuk } from "@/features/auth/HalamanMasuk";
import { RuteTerlindungi } from "@/features/auth/RuteTerlindungi";
import { HalamanAwal } from "@/features/publik/HalamanAwal";

const HalamanDaftar = lazy(() =>
  import("@/features/auth/HalamanDaftar").then((m) => ({ default: m.HalamanDaftar })),
);
const HalamanVerifikasiEmail = lazy(() =>
  import("@/features/auth/HalamanVerifikasiEmail").then((m) => ({
    default: m.HalamanVerifikasiEmail,
  })),
);
const HalamanLupaPassword = lazy(() =>
  import("@/features/auth/HalamanLupaPassword").then((m) => ({
    default: m.HalamanLupaPassword,
  })),
);
const HalamanResetPassword = lazy(() =>
  import("@/features/auth/HalamanResetPassword").then((m) => ({
    default: m.HalamanResetPassword,
  })),
);
const HalamanSetupDevAdmin = lazy(() =>
  import("@/features/auth/HalamanSetupDevAdmin").then((m) => ({
    default: m.HalamanSetupDevAdmin,
  })),
);
const HalamanUndangan = lazy(() =>
  import("@/features/auth/HalamanUndangan").then((m) => ({ default: m.HalamanUndangan })),
);
const HalamanBeranda = lazy(() =>
  import("@/features/beranda/HalamanBeranda").then((m) => ({ default: m.HalamanBeranda })),
);
const HalamanProfil = lazy(() =>
  import("@/features/profil/HalamanProfil").then((m) => ({ default: m.HalamanProfil })),
);
const HalamanDaftarPemilik = lazy(() =>
  import("@/features/onboarding/HalamanDaftarPemilik").then((m) => ({
    default: m.HalamanDaftarPemilik,
  })),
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

function RuteAkar() {
  const { siap, terautentikasi } = useAuth();

  if (!siap) {
    return (
      <div className="mx-auto max-w-md p-6">
        <Memuat keterangan="Memeriksa sesi Anda..." />
      </div>
    );
  }

  if (!terautentikasi) {
    return <HalamanAwal />;
  }

  return (
    <AppLayout>
      <Suspense fallback={<Memuat keterangan="Memuat beranda..." />}>
        <HalamanBeranda />
      </Suspense>
    </AppLayout>
  );
}

function HalamanBelumTersedia() {
  return (
    <TampilanKosong
      judul="Layar belum tersedia"
      keterangan="Menu ini disiapkan sebagai bagian dari kerangka navigasi dan akan hadir pada fase operasional berikutnya."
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
    <Suspense fallback={<Memuat keterangan="Memuat halaman..." />}>
      <Routes>
        <Route path="/" element={<RuteAkar />} />
        <Route path="/masuk" element={<HalamanMasuk />} />
        <Route path="/daftar" element={<HalamanDaftar />} />
        <Route path="/verifikasi-email" element={<HalamanVerifikasiEmail />} />
        <Route path="/lupa-password" element={<HalamanLupaPassword />} />
        <Route path="/reset-password" element={<HalamanResetPassword />} />
        <Route path="/setup-dev-admin" element={<HalamanSetupDevAdmin />} />
        <Route path="/undangan" element={<HalamanUndangan />} />
        <Route element={<ShellTerlindungi />}>
          <Route path="/profil" element={<HalamanProfil />} />
          <Route path="/daftar-pemilik" element={<HalamanDaftarPemilik />} />
          <Route path="*" element={<HalamanBelumTersedia />} />
        </Route>
      </Routes>
    </Suspense>
  );
}
