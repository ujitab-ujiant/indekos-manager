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
}

/**
 * Daftar menu sementara bertipe identik dengan kontrak GET /api/v1/me/menu (W2).
 * Seluruh navigasi dirender dari data ini dan disaring lewat izin aktif.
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
        kunci: "jelajah",
        label: "Jelajah",
        path: "/jelajah",
        grup: "Utama",
        ikon: "kamar",
        utamaDiHp: true,
      },
      {
        kunci: "kost_saya",
        label: "Kost Saya",
        path: "/kost-saya",
        grup: "Hunian",
        ikon: "penghuni",
        utamaDiHp: true,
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
        grup: "Operasional",
        ikon: "kamar",
        permissionWajib: "kamar.view",
        utamaDiHp: true,
      },
      {
        kunci: "kontrak",
        label: "Penghuni",
        path: "/penghuni",
        grup: "Operasional",
        ikon: "penghuni",
        permissionWajib: "kontrak.view",
        utamaDiHp: true,
      },
      {
        kunci: "pembayaran",
        label: "Pembayaran",
        path: "/pembayaran",
        grup: "Keuangan",
        ikon: "keuangan",
        permissionWajib: "pembayaran.view",
        utamaDiHp: true,
      },
      {
        kunci: "profil",
        label: "Profil",
        path: "/profil",
        grup: "Akun",
        ikon: "profil",
        utamaDiHp: false,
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
        grup: "Operasional",
        ikon: "kamar",
        permissionWajib: "kamar.view",
        utamaDiHp: true,
      },
      {
        kunci: "pembayaran",
        label: "Pembayaran",
        path: "/pembayaran",
        grup: "Keuangan",
        ikon: "keuangan",
        permissionWajib: "pembayaran.view",
        utamaDiHp: true,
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
