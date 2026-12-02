import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { buatApiClient, panggilRefreshCookie } from "@/lib/api/client";
import type { KonteksMode } from "@/lib/menu";

export interface PenggunaSesi {
  id: string;
  nama: string;
  email: string;
}

export interface DataSesi {
  pengguna: PenggunaSesi;
  daftarMode: KonteksMode[];
  modeAktifId: string;
}

interface AuthContextValue {
  siap: boolean;
  terautentikasi: boolean;
  sesi: DataSesi | null;
  modeAktif: KonteksMode | null;
  izin: ReadonlySet<string>;
  api: ReturnType<typeof buatApiClient>;
  masukPratinjau: (nama?: string) => void;
  pilihMode: (modeId: string) => void;
  keluar: () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

const DAFTAR_MODE_PRATINJAU: KonteksMode[] = [
  {
    id: "mode-pengguna",
    tipe: "pengguna",
    label: "Pengguna",
    sublabel: "Jelajah & Kost Saya",
    izin: [],
  },
  {
    id: "mode-pemilik",
    tipe: "pemilik",
    label: "Pemilik — Kos Contoh",
    sublabel: "Semua properti di workspace",
    izin: [
      "kamar.view",
      "kamar.create",
      "kontrak.view",
      "kontrak.activate",
      "pembayaran.view",
      "pembayaran.record",
    ],
  },
  {
    id: "mode-staf",
    tipe: "staf",
    label: "Staf — Penjaga Cabang Utama",
    sublabel: "Properti ditugaskan",
    izin: ["kamar.view", "pembayaran.view"],
  },
];

function buatPenampungToken(awal: string | null) {
  let nilai = awal;
  return {
    ambil: () => nilai,
    atur: (v: string | null) => {
      nilai = v;
    },
  };
}

export function AuthProvider({
  children,
  sesiAwal = null,
  lewatiRefreshAwal = true,
}: {
  children: ReactNode;
  sesiAwal?: DataSesi | null;
  lewatiRefreshAwal?: boolean;
}) {
  // Token akses hanya hidup di memori proses (tidak pernah di localStorage/sessionStorage).
  const [tokenStore] = useState(() => buatPenampungToken(sesiAwal ? "memori-sesi-w0" : null));
  const [sesi, setSesi] = useState<DataSesi | null>(sesiAwal);
  const [siap, setSiap] = useState<boolean>(lewatiRefreshAwal || sesiAwal !== null);

  const keluar = useCallback(() => {
    tokenStore.atur(null);
    setSesi(null);
  }, [tokenStore]);

  const refreshAccessToken = useCallback(async () => {
    try {
      const hasil = await panggilRefreshCookie();
      if (!hasil) return null;
      tokenStore.atur(hasil.accessToken);
      return hasil.accessToken;
    } catch {
      return null;
    }
  }, [tokenStore]);

  useEffect(() => {
    if (lewatiRefreshAwal || sesiAwal !== null) return;
    let aktif = true;
    void refreshAccessToken().finally(() => {
      if (aktif) setSiap(true);
    });
    return () => {
      aktif = false;
    };
  }, [lewatiRefreshAwal, refreshAccessToken, sesiAwal]);

  const api = useMemo(
    () =>
      buatApiClient({
        getAccessToken: tokenStore.ambil,
        refreshAccessToken,
        onUnauthorized: keluar,
      }),
    [keluar, refreshAccessToken, tokenStore],
  );

  const masukPratinjau = useCallback(
    (nama = "Pengelola Uji") => {
      tokenStore.atur("memori-sesi-pratinjau-w0");
      setSesi({
        pengguna: {
          id: "akun-pratinjau-w0",
          nama,
          email: "pengelola@example.invalid",
        },
        daftarMode: DAFTAR_MODE_PRATINJAU,
        modeAktifId: "mode-pemilik",
      });
      setSiap(true);
    },
    [tokenStore],
  );

  const pilihMode = useCallback((modeId: string) => {
    setSesi((prev) => {
      if (!prev) return prev;
      const ada = prev.daftarMode.some((m) => m.id === modeId);
      return ada ? { ...prev, modeAktifId: modeId } : prev;
    });
  }, []);

  const modeAktif = useMemo(() => {
    if (!sesi) return null;
    return sesi.daftarMode.find((m) => m.id === sesi.modeAktifId) ?? sesi.daftarMode[0] ?? null;
  }, [sesi]);

  const izin = useMemo<ReadonlySet<string>>(() => new Set(modeAktif?.izin ?? []), [modeAktif]);

  const nilai = useMemo<AuthContextValue>(
    () => ({
      siap,
      terautentikasi: sesi !== null,
      sesi,
      modeAktif,
      izin,
      api,
      masukPratinjau,
      pilihMode,
      keluar,
    }),
    [api, izin, keluar, masukPratinjau, modeAktif, pilihMode, sesi, siap],
  );

  return <AuthContext.Provider value={nilai}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth harus dipakai di dalam AuthProvider");
  }
  return ctx;
}
