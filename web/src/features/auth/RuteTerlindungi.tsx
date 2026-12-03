import { useEffect, useState, type ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { Memuat } from "@/components/ui/Memuat";
import { useAuth } from "./authContext";

const PESAN_DAFTAR_PEMILIK =
  "Masuk dengan akun Anda, atau daftar akun gratis dulu. Setelah itu Anda diarahkan ke pengajuan verifikasi pemilik kos.";

export function RuteTerlindungi({ children }: { children: ReactNode }) {
  const { siap, lewatiRefreshAwal, terautentikasi, cobaPulihkanSekali } = useAuth();
  const lokasi = useLocation();
  const [sudahCek, setSudahCek] = useState(() => lewatiRefreshAwal);

  useEffect(() => {
    if (!siap || terautentikasi || sudahCek) return;
    let aktif = true;
    void cobaPulihkanSekali().finally(() => {
      if (aktif) {
        setSudahCek(true);
      }
    });
    return () => {
      aktif = false;
    };
  }, [cobaPulihkanSekali, siap, sudahCek, terautentikasi]);

  if (!siap || (!terautentikasi && !sudahCek)) {
    return (
      <div className="mx-auto max-w-md p-6">
        <Memuat keterangan="Memeriksa sesi Anda..." />
      </div>
    );
  }

  if (!terautentikasi) {
    const keDaftarPemilik = lokasi.pathname === "/daftar-pemilik";
    return (
      <Navigate
        to="/masuk"
        replace
        state={{
          dari: `${lokasi.pathname}${lokasi.search}`,
          ...(keDaftarPemilik ? { pesanKonteks: PESAN_DAFTAR_PEMILIK } : {}),
        }}
      />
    );
  }

  return <>{children}</>;
}
