import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import {
  buatApiClient,
  panggilKeluarCookie,
  panggilRefreshCookie,
  unwrapApi,
} from "@/lib/api/client";
import type { components } from "@/lib/api/schema";
import type { KonteksMode } from "@/lib/menu";

export type RingkasanAkunApi = components["schemas"]["RingkasanAkun"];
export type KeanggotaanItemApi = components["schemas"]["KeanggotaanItem"];

export interface PenggunaSesi {
  id: string;
  nama: string;
  email: string;
  telepon?: string;
  peranPlatform?: string;
  emailTerverifikasi?: boolean;
  totpAktif?: boolean;
}

export interface DataSesi {
  pengguna: PenggunaSesi;
  keanggotaan?: KeanggotaanItemApi[];
  daftarMode: KonteksMode[];
  modeAktifId: string;
}

interface AuthContextValue {
  siap: boolean;
  lewatiRefreshAwal: boolean;
  terautentikasi: boolean;
  sesi: DataSesi | null;
  modeAktif: KonteksMode | null;
  izin: ReadonlySet<string>;
  api: ReturnType<typeof buatApiClient>;
  ambilAccessToken: () => string | null;
  refreshAccessToken: () => Promise<string | null>;
  terapkanSesi: (accessToken: string, akun: RingkasanAkunApi) => Promise<DataSesi>;
  muatUlangProfil: () => Promise<void>;
  cobaPulihkanSekali: () => Promise<boolean>;
  pilihMode: (modeId: string) => void;
  keluar: () => Promise<void>;
}

const KUNCI_ADA_SESI = "indekos.ada_sesi";
const KUNCI_MODE_AKTIF = "indekos.mode_aktif";

const IZIN_PEMILIK_SEMENTARA = [
  "kamar.view",
  "kamar.create",
  "kontrak.view",
  "kontrak.activate",
  "pembayaran.view",
  "pembayaran.record",
] as const;

const IZIN_STAF_SEMENTARA = ["kamar.view", "pembayaran.view"] as const;

const AuthContext = createContext<AuthContextValue | null>(null);

function bacaStorageAman(kunci: string): string | null {
  try {
    return typeof window !== "undefined" ? window.localStorage.getItem(kunci) : null;
  } catch {
    return null;
  }
}

function tulisStorageAman(kunci: string, nilai: string | null): void {
  try {
    if (typeof window === "undefined") return;
    if (nilai === null) {
      window.localStorage.removeItem(kunci);
    } else {
      window.localStorage.setItem(kunci, nilai);
    }
  } catch {
    // Abaikan kegagalan storage (mis. private mode ketat)
  }
}

function buatPenampungToken(awal: string | null) {
  let nilai = awal;
  return {
    ambil: () => nilai,
    atur: (v: string | null) => {
      nilai = v;
    },
  };
}

function petakanAkun(akun: RingkasanAkunApi): PenggunaSesi {
  return {
    id: akun.id,
    nama: akun.nama,
    email: akun.email,
    telepon: akun.telepon,
    peranPlatform: akun.peran_platform,
    emailTerverifikasi: akun.email_terverifikasi,
    totpAktif: akun.totp_aktif,
  };
}

function bangunDaftarMode(keanggotaan: KeanggotaanItemApi[]): KonteksMode[] {
  const modes: KonteksMode[] = [
    {
      id: "mode-pengguna",
      tipe: "pengguna",
      label: "Pengguna",
      sublabel: "Jelajah & Kost Saya",
      izin: [],
    },
  ];

  for (const k of keanggotaan) {
    if (k.peran_sistem === "owner") {
      modes.push({
        id: `ws-owner-${k.workspace_id}`,
        tipe: "pemilik",
        label: `Pemilik — ${k.workspace_nama}`,
        sublabel:
          k.workspace_status === "active"
            ? "Semua properti di workspace"
            : `Workspace (${k.workspace_status})`,
        izin: IZIN_PEMILIK_SEMENTARA,
      });
    } else {
      modes.push({
        id: `ws-staf-${k.workspace_id}`,
        tipe: "staf",
        label: `Staf — ${k.workspace_nama}`,
        sublabel: "Properti ditugaskan",
        izin: IZIN_STAF_SEMENTARA,
      });
    }
  }

  return modes;
}

function pilihModeDefault(daftarMode: KonteksMode[], preferensiId?: string | null): string {
  if (preferensiId && daftarMode.some((m) => m.id === preferensiId)) {
    return preferensiId;
  }
  const modeKelola = daftarMode.find((m) => m.tipe !== "pengguna");
  return modeKelola?.id ?? daftarMode[0]?.id ?? "mode-pengguna";
}

function bangunDataSesi(
  akun: RingkasanAkunApi,
  keanggotaan: KeanggotaanItemApi[],
  preferensiId?: string | null,
): DataSesi {
  const daftarMode = bangunDaftarMode(keanggotaan);
  return {
    pengguna: petakanAkun(akun),
    keanggotaan,
    daftarMode,
    modeAktifId: pilihModeDefault(daftarMode, preferensiId),
  };
}

export function AuthProvider({
  children,
  sesiAwal = null,
  lewatiRefreshAwal = true,
  onKeluar,
}: {
  children: ReactNode;
  sesiAwal?: DataSesi | null;
  lewatiRefreshAwal?: boolean;
  onKeluar?: () => void;
}) {
  // Token akses hanya hidup di memori proses (tidak pernah di localStorage/sessionStorage).
  const [tokenStore] = useState(() => buatPenampungToken(sesiAwal ? "memori-sesi-uji" : null));
  const [sesi, setSesi] = useState<DataSesi | null>(sesiAwal);
  const [siap, setSiap] = useState<boolean>(
    () => lewatiRefreshAwal || sesiAwal !== null || bacaStorageAman(KUNCI_ADA_SESI) !== "1",
  );
  const sudahCobaPulihkanRef = useRef(false);

  const bersihkanSesiLokal = useCallback(() => {
    tokenStore.atur(null);
    tulisStorageAman(KUNCI_ADA_SESI, null);
    tulisStorageAman(KUNCI_MODE_AKTIF, null);
    setSesi(null);
    onKeluar?.();
  }, [onKeluar, tokenStore]);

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

  const api = useMemo(
    () =>
      buatApiClient({
        getAccessToken: tokenStore.ambil,
        refreshAccessToken,
        onUnauthorized: bersihkanSesiLokal,
      }),
    [bersihkanSesiLokal, refreshAccessToken, tokenStore],
  );

  const muatDataSesiDariCookie = useCallback(async (): Promise<DataSesi | null> => {
    const tokenBaru = await refreshAccessToken();
    if (!tokenBaru) {
      tulisStorageAman(KUNCI_ADA_SESI, null);
      return null;
    }
    try {
      const profil = await api.GET("/api/v1/me").then(unwrapApi);
      const preferensi = bacaStorageAman(KUNCI_MODE_AKTIF);
      tulisStorageAman(KUNCI_ADA_SESI, "1");
      return bangunDataSesi(profil.akun, profil.keanggotaan, preferensi);
    } catch {
      tokenStore.atur(null);
      tulisStorageAman(KUNCI_ADA_SESI, null);
      return null;
    }
  }, [api, refreshAccessToken, tokenStore]);

  useEffect(() => {
    if (lewatiRefreshAwal || sesiAwal !== null || siap) return;
    let aktif = true;
    sudahCobaPulihkanRef.current = true;
    void muatDataSesiDariCookie().then(
      (hasilSesi) => {
        if (!aktif) return;
        if (hasilSesi) setSesi(hasilSesi);
        setSiap(true);
      },
      () => {
        if (aktif) setSiap(true);
      },
    );
    return () => {
      aktif = false;
    };
  }, [lewatiRefreshAwal, muatDataSesiDariCookie, sesiAwal, siap]);

  const cobaPulihkanSekali = useCallback(async (): Promise<boolean> => {
    if (lewatiRefreshAwal || sesiAwal !== null) {
      return sesi !== null;
    }
    if (sesi !== null) return true;
    if (sudahCobaPulihkanRef.current) return false;
    sudahCobaPulihkanRef.current = true;
    const hasilSesi = await muatDataSesiDariCookie();
    if (hasilSesi) {
      setSesi(hasilSesi);
      return true;
    }
    return false;
  }, [lewatiRefreshAwal, muatDataSesiDariCookie, sesi, sesiAwal]);

  const terapkanSesi = useCallback(
    async (accessToken: string, akun: RingkasanAkunApi): Promise<DataSesi> => {
      tokenStore.atur(accessToken);
      tulisStorageAman(KUNCI_ADA_SESI, "1");
      const preferensi = bacaStorageAman(KUNCI_MODE_AKTIF);
      let dataSesi: DataSesi;
      try {
        const profil = await api.GET("/api/v1/me").then(unwrapApi);
        dataSesi = bangunDataSesi(profil.akun, profil.keanggotaan, preferensi);
      } catch {
        dataSesi = bangunDataSesi(akun, [], preferensi);
      }
      setSesi(dataSesi);
      setSiap(true);
      return dataSesi;
    },
    [api, tokenStore],
  );

  const muatUlangProfil = useCallback(async (): Promise<void> => {
    const profil = await api.GET("/api/v1/me").then(unwrapApi);
    setSesi((prev) =>
      bangunDataSesi(
        profil.akun,
        profil.keanggotaan,
        prev?.modeAktifId ?? bacaStorageAman(KUNCI_MODE_AKTIF),
      ),
    );
  }, [api]);

  const keluar = useCallback(async () => {
    try {
      await panggilKeluarCookie();
    } catch {
      // Tetap bersihkan sesi lokal walaupun jaringan sedang terputus.
    }
    bersihkanSesiLokal();
  }, [bersihkanSesiLokal]);

  const pilihMode = useCallback((modeId: string) => {
    tulisStorageAman(KUNCI_MODE_AKTIF, modeId);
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
      lewatiRefreshAwal,
      terautentikasi: sesi !== null,
      sesi,
      modeAktif,
      izin,
      api,
      ambilAccessToken: tokenStore.ambil,
      refreshAccessToken,
      terapkanSesi,
      muatUlangProfil,
      cobaPulihkanSekali,
      pilihMode,
      keluar,
    }),
    [
      api,
      cobaPulihkanSekali,
      izin,
      keluar,
      lewatiRefreshAwal,
      modeAktif,
      muatUlangProfil,
      pilihMode,
      refreshAccessToken,
      sesi,
      siap,
      terapkanSesi,
      tokenStore,
    ],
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
