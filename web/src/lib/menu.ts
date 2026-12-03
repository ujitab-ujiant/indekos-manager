export type ModeTipe = "pengguna" | "pemilik" | "staf";

export interface KonteksMode {
  id: string;
  tipe: ModeTipe;
  label: string;
  sublabel: string;
  izin: readonly string[];
}

export type IkonMenu = "beranda" | "kamar" | "penghuni" | "keuangan" | "profil";

export interface MenuItem {
  kunci: string;
  label: string;
  path: string;
  grup: string;
  ikon: IkonMenu;
  permissionWajib?: string;
  utamaDiHp?: boolean;
  segeraHadir?: boolean;
}

/**
 * Daftar menu sementara bertipe identik dengan kontrak GET /api/v1/me/menu (W2).
 * Rute fase berikutnya ditandai segeraHadir agar tidak tampil sebagai tautan mati (R-24).
 */
export function ambilMenuMode(tipe: ModeTipe, izinSet: ReadonlySet<string>): MenuItem[] {
  const katalog: Record<ModeTipe, MenuItem[]> = {
    pengguna: [
      {
        kunci: "beranda",
        label: "Beranda",
        path: "/",
        grup: "Utama",
        ikon: "beranda",
        utamaDiHp: true,
      },
      {
        kunci: "daftar_pemilik",
        label: "Daftar Pemilik",
        path: "/daftar-pemilik",
        grup: "Utama",
        ikon: "kamar",
        utamaDiHp: true,
      },
      {
        kunci: "jelajah",
        label: "Jelajah",
        path: "/jelajah",
        grup: "Fase Berikutnya",
        ikon: "kamar",
        segeraHadir: true,
      },
      {
        kunci: "kost_saya",
        label: "Kost Saya",
        path: "/kost-saya",
        grup: "Fase Berikutnya",
        ikon: "penghuni",
        segeraHadir: true,
      },
      {
        kunci: "profil",
        label: "Profil",
        path: "/profil",
        grup: "Akun",
        ikon: "profil",
        utamaDiHp: true,
      },
    ],
    pemilik: [
      {
        kunci: "beranda",
        label: "Ringkasan",
        path: "/",
        grup: "Utama",
        ikon: "beranda",
        utamaDiHp: true,
      },
      {
        kunci: "kamar",
        label: "Kamar",
        path: "/kamar",
        grup: "Segera Hadir (W2-W4)",
        ikon: "kamar",
        permissionWajib: "kamar.view",
        segeraHadir: true,
      },
      {
        kunci: "kontrak",
        label: "Penghuni",
        path: "/penghuni",
        grup: "Segera Hadir (W2-W4)",
        ikon: "penghuni",
        permissionWajib: "kontrak.view",
        segeraHadir: true,
      },
      {
        kunci: "pembayaran",
        label: "Pembayaran",
        path: "/pembayaran",
        grup: "Segera Hadir (W2-W4)",
        ikon: "keuangan",
        permissionWajib: "pembayaran.view",
        segeraHadir: true,
      },
      {
        kunci: "profil",
        label: "Profil",
        path: "/profil",
        grup: "Akun",
        ikon: "profil",
        utamaDiHp: true,
      },
    ],
    staf: [
      {
        kunci: "beranda",
        label: "Ringkasan",
        path: "/",
        grup: "Utama",
        ikon: "beranda",
        utamaDiHp: true,
      },
      {
        kunci: "kamar",
        label: "Kamar",
        path: "/kamar",
        grup: "Segera Hadir (W2-W4)",
        ikon: "kamar",
        permissionWajib: "kamar.view",
        segeraHadir: true,
      },
      {
        kunci: "pembayaran",
        label: "Pembayaran",
        path: "/pembayaran",
        grup: "Segera Hadir (W2-W4)",
        ikon: "keuangan",
        permissionWajib: "pembayaran.view",
        segeraHadir: true,
      },
      {
        kunci: "profil",
        label: "Profil",
        path: "/profil",
        grup: "Akun",
        ikon: "profil",
        utamaDiHp: true,
      },
    ],
  };

  return katalog[tipe].filter((item) => !item.permissionWajib || izinSet.has(item.permissionWajib));
}
