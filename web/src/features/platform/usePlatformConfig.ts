import { useQuery } from "@tanstack/react-query";
import { useAuth } from "@/features/auth/authContext";
import { unwrapApi } from "@/lib/api/client";
import type { components } from "@/lib/api/schema";

export type PlatformPublicConfig = components["schemas"]["PlatformPublicConfig"];

export const CONFIG_PLATFORM_DEFAULT: PlatformPublicConfig = {
  branding: {
    nama: import.meta.env.VITE_APP_BRAND_NAME || "Indekos",
    slogan: "Manajemen kos terpadu dari kamar hingga laporan kas",
    logo_url: import.meta.env.VITE_APP_LOGO_URL || "/brand/logo-mark.png",
  },
  halaman_awal: {
    judul: "Kelola operasional kos lebih tertib",
    subjudul:
      "Pantau kamar, kontrak, tagihan, pembayaran cepat, dan laporan kas dalam satu workspace.",
    daftar_keunggulan: [
      "Status kamar dan okupansi dihitung otomatis",
      "Catat pembayaran dalam beberapa ketukan",
      "Laporan kas append-only dan deposit terpantau",
    ],
    tampil_tombol_daftar_pemilik: true,
    tampil_tombol_aktivasi_penghuni: true,
  },
};

export function usePlatformConfig(): {
  config: PlatformPublicConfig;
  memuat: boolean;
} {
  const { api } = useAuth();

  const query = useQuery({
    queryKey: ["platform", "config"],
    queryFn: async (): Promise<PlatformPublicConfig> => {
      try {
        return await api.GET("/api/v1/platform/config").then(unwrapApi);
      } catch {
        return CONFIG_PLATFORM_DEFAULT;
      }
    },
    staleTime: 5 * 60_000,
    placeholderData: CONFIG_PLATFORM_DEFAULT,
  });

  return {
    config: query.data ?? CONFIG_PLATFORM_DEFAULT,
    memuat: query.isFetching,
  };
}
