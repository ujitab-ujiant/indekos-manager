import { useCallback } from "react";
import { useAuth } from "@/features/auth/authContext";

/**
 * Hook pemeriksaan izin sisi klien untuk mengatur tampilan tombol/menu.
 * Keamanan sesungguhnya selalu ditegakkan oleh server.
 */
export function useIzin() {
  const { izin } = useAuth();
  const can = useCallback((kunciIzin: string) => izin.has(kunciIzin), [izin]);
  return { izin, can };
}
