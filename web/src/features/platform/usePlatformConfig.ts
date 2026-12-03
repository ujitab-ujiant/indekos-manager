import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";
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
    judul: "Temukan kos nyaman sesuai lokasimu",
    subjudul:
      "Cari kos terdekat, filter wilayah dan harga, cek kamar tersedia, hingga pantau tagihan kos yang sedang dihuni dari satu akun.",
    judul_pemilik: "Punya kos sendiri tapi bingung pencatatan?",
    subjudul_pemilik:
      "Dari akun yang sama, beralih ke mode Pemilik untuk mencatat kamar, kontrak, pembayaran cepat, dan laporan kas secara tertib.",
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

  const config = query.data ?? CONFIG_PLATFORM_DEFAULT;

  useEffect(() => {
    if (typeof document === "undefined") return;
    const nama = config.branding.nama?.trim();
    const slogan = config.branding.slogan?.trim();
    if (nama) {
      document.title = slogan ? `${nama} — ${slogan}` : nama;
    }
  }, [config.branding.nama, config.branding.slogan]);

  return {
    config,
    memuat: query.isFetching,
  };
}
