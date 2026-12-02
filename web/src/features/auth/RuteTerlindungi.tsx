import type { ReactNode } from "react";
import { Navigate, useLocation } from "react-router-dom";
import { Memuat } from "@/components/ui/Memuat";
import { useAuth } from "./authContext";

export function RuteTerlindungi({ children }: { children: ReactNode }) {
  const { siap, terautentikasi } = useAuth();
  const lokasi = useLocation();

  if (!siap) {
    return (
      <div className="mx-auto max-w-md p-6">
        <Memuat keterangan="Memeriksa sesi Anda..." />
      </div>
    );
  }

  if (!terautentikasi) {
    return <Navigate to="/masuk" replace state={{ dari: lokasi.pathname }} />;
  }

  return <>{children}</>;
}
