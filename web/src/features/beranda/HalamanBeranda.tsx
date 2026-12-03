import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Link } from "react-router-dom";
import { Dialog } from "@/components/ui/Dialog";
import { Kartu } from "@/components/ui/Kartu";
import { Lencana } from "@/components/ui/Lencana";
import { TabelKartu, type KolomTabel } from "@/components/ui/TabelKartu";
import { Tombol } from "@/components/ui/Tombol";
import { useToast } from "@/components/ui/Toast";
import { useAuth } from "@/features/auth/authContext";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import { formatRupiah, formatTanggalProperti, terbilangRupiah } from "@/lib/format";
import { useIzin } from "@/lib/izin";

interface ContohKamar {
  id: string;
  nomor: string;
  properti: string;
  harga: number;
  jatuhTempo: string;
  status: "tersedia" | "terisi" | "sebagian";
}

const DATA_RINGKASAN: ContohKamar[] = [
  {
    id: "k-101",
    nomor: "Kamar 101",
    properti: "Kos Contoh (WIB)",
    harga: 1_850_000,
    jatuhTempo: "2026-12-05",
    status: "terisi",
  },
  {
    id: "k-102",
    nomor: "Kamar 102",
    properti: "Kos Contoh (WIB)",
    harga: 2_100_000,
    jatuhTempo: "2026-12-10",
    status: "sebagian",
  },
  {
    id: "k-201",
    nomor: "Kamar 201",
    properti: "Kos Contoh (WIB)",
    harga: 1_750_000,
    jatuhTempo: "2026-12-01",
    status: "tersedia",
  },
];

export function HalamanBeranda() {
  const { api, sesi, modeAktif } = useAuth();
  const { can } = useIzin();
  const { tampilkan } = useToast();
  const [dialogTerbuka, setDialogTerbuka] = useState(false);

  const punyaWorkspaceKelola = Boolean(sesi?.keanggotaan && sesi.keanggotaan.length > 0);
  const wajib2FA =
    Boolean(sesi?.pengguna.peranPlatform) ||
    Boolean(sesi?.keanggotaan?.some((k) => k.peran_sistem === "owner"));
  const belumAktif2FA = wajib2FA && !sesi?.pengguna.totpAktif;

  const queryKesiapan = useQuery({
    queryKey: ["api-kesehatan"],
    queryFn: async () => {
      const [health, ready] = await Promise.all([
        api.GET("/healthz").then(unwrapApi),
        api.GET("/readyz").then(unwrapApi),
      ]);
      return { health, ready };
    },
  });

  const kolomLain: KolomTabel<ContohKamar>[] = [
    {
      kunci: "properti",
      judul: "Properti",
      render: (r) => r.properti,
    },
    {
      kunci: "jatuhTempo",
      judul: "Jatuh Tempo",
      render: (r) => formatTanggalProperti(r.jatuhTempo, "Asia/Jakarta"),
    },
    {
      kunci: "harga",
      judul: "Tarif Bulanan",
      angka: true,
      render: (r) => (
        <span className="font-medium text-[var(--color-teks)]">{formatRupiah(r.harga)}</span>
      ),
    },
    {
      kunci: "status",
      judul: "Status",
      render: (r) => {
        if (r.status === "terisi") return <Lencana varian="sukses">Terisi</Lencana>;
        if (r.status === "sebagian") return <Lencana varian="peringatan">Sebagian</Lencana>;
        return <Lencana varian="netral">Tersedia</Lencana>;
      },
    },
  ];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-[var(--color-teks)] sm:text-2xl">
            Halo, {sesi?.pengguna.nama ?? "Pengguna"}
          </h1>
          <p className="mt-1 text-sm text-[var(--color-teks-sekunder)]">
            Konteks aktif:{" "}
            <span className="font-medium text-[var(--color-teks)]">{modeAktif?.label ?? "-"}</span>
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Tombol varian="sekunder" onClick={() => setDialogTerbuka(true)}>
            Uji Dialog
          </Tombol>
          {can("kontrak.activate") ? (
            <Tombol
              onClick={() =>
                tampilkan("Izin kontrak.activate aktif untuk mode saat ini.", "sukses")
              }
            >
              Aksi Berizin
            </Tombol>
          ) : null}
        </div>
      </div>

      {belumAktif2FA ? (
        <Kartu>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="min-w-0 space-y-1">
              <div className="flex items-center gap-2">
                <Lencana varian="peringatan">Wajib 2FA</Lencana>
                <p className="text-sm font-semibold text-[var(--color-teks)]">
                  Aktifkan Autentikasi Dua Langkah
                </p>
              </div>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                Akun Pemilik Kos dan Dev Admin diwajibkan menyalakan 2FA TOTP melalui halaman
                Profil.
              </p>
            </div>
            <Link
              to="/profil"
              className="inline-flex min-h-11 items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
            >
              Aktifkan 2FA Sekarang
            </Link>
          </div>
        </Kartu>
      ) : null}

      {!punyaWorkspaceKelola ? (
        <Kartu
          judul="Mulai Kelola Properti Kos Anda"
          subjudul="Anda saat ini masuk sebagai akun Pengguna."
        >
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="max-w-2xl text-sm text-[var(--color-teks-sekunder)]">
              Ingin mencatat kamar, kontrak sewa, dan kas properti kos? Ajukan verifikasi pemilik
              kos atau aktivasi undangan dari pengelola Anda.
            </p>
            <div className="flex flex-wrap gap-2">
              <Link
                to="/daftar-pemilik"
                className="inline-flex min-h-11 items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
              >
                Daftar sebagai Pemilik Kos
              </Link>
              <Link
                to="/profil"
                className="inline-flex min-h-11 items-center justify-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-4 py-2 text-sm font-medium text-[var(--color-teks)] hover:bg-[var(--color-permukaan-halus)]"
              >
                Pengaturan Akun &amp; 2FA
              </Link>
            </div>
          </div>
        </Kartu>
      ) : null}

      {/* Ringkasan metrik 3 kolom */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <Kartu judul="Status API Go">
          {queryKesiapan.isPending ? (
            <p className="text-sm text-[var(--color-teks-sekunder)]">Memeriksa koneksi...</p>
          ) : queryKesiapan.isError ? (
            <div className="space-y-2">
              <Lencana varian="bahaya">Terputus</Lencana>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                {pesanGalatAman(queryKesiapan.error)}
              </p>
              <Tombol varian="sekunder" onClick={() => void queryKesiapan.refetch()}>
                Coba lagi
              </Tombol>
            </div>
          ) : (
            <div className="space-y-1.5">
              <div className="flex flex-wrap items-center gap-2">
                <Lencana varian="sukses">{queryKesiapan.data.health.status.toUpperCase()}</Lencana>
                <Lencana varian="emas">DB: {queryKesiapan.data.ready.database}</Lencana>
              </div>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                Terhubung langsung ke endpoint `/healthz` dan `/readyz`.
              </p>
            </div>
          )}
        </Kartu>

        <Kartu judul="Format Rupiah &amp; Terbilang">
          <p className="tabular-nums text-xl font-semibold text-[var(--color-teks)]">
            {formatRupiah(2_532_000)}
          </p>
          <p className="mt-1 text-xs capitalize text-[var(--color-teks-sekunder)]">
            {terbilangRupiah(2_532_000)}
          </p>
        </Kartu>

        <Kartu judul="Zona Properti (WIB)">
          <p className="tabular-nums text-xl font-semibold text-[var(--color-teks)]">
            {formatTanggalProperti("2026-12-02", "Asia/Jakarta")}
          </p>
          <p className="mt-1 text-xs text-[var(--color-teks-sekunder)]">
            Tanggal sewa selalu mengikuti zona waktu properti.
          </p>
        </Kartu>
      </div>

      {/* Contoh tabel adaptif -> kartu di layar HP */}
      <div className="space-y-2.5">
        <div className="flex items-center justify-between gap-2">
          <h2 className="text-base font-semibold text-[var(--color-teks)]">
            Pratinjau Daftar Kamar
          </h2>
          <span className="text-xs text-[var(--color-teks-sekunder)]">
            Modul kamar hadir di Fase W2
          </span>
        </div>
        <TabelKartu
          keterangan="Contoh daftar kamar responsif"
          data={DATA_RINGKASAN}
          ambilKunci={(r) => r.id}
          kolomUtama={{
            kunci: "nomor",
            judul: "Kamar",
            render: (r) => r.nomor,
          }}
          kolomLain={kolomLain}
        />
      </div>

      <Dialog
        terbuka={dialogTerbuka}
        onTutup={() => setDialogTerbuka(false)}
        judul="Pratinjau Dialog Bawaan"
      >
        <div className="space-y-4">
          <p className="text-sm text-[var(--color-teks-sekunder)]">
            Dialog ini memakai elemen HTML <code>&lt;dialog&gt;</code> dengan{" "}
            <code>showModal()</code>, tombol Esc, dan klik di luar untuk menutup.
          </p>
          <div className="flex justify-end gap-2">
            <Tombol varian="sekunder" onClick={() => setDialogTerbuka(false)}>
              Tutup
            </Tombol>
            <Tombol
              onClick={() => {
                setDialogTerbuka(false);
                tampilkan("Dialog berhasil ditutup.", "info");
              }}
            >
              Simpan &amp; Tutup
            </Tombol>
          </div>
        </div>
      </Dialog>
    </div>
  );
}
