import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { Link } from "react-router-dom";
import { z } from "zod";
import { Dialog } from "@/components/ui/Dialog";
import { Kartu } from "@/components/ui/Kartu";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Lencana, type VarianLencana } from "@/components/ui/Lencana";
import { Memuat } from "@/components/ui/Memuat";
import { Tombol } from "@/components/ui/Tombol";
import { useToast } from "@/components/ui/Toast";
import { useAuth } from "@/features/auth/authContext";
import { unwrapApi } from "@/lib/api/client";
import { ApiError, pesanGalatAman } from "@/lib/api/errors";
import type { components } from "@/lib/api/schema";
import { UnggahDokumenField, type DokumenPengajuanItem } from "./UnggahDokumenField";

type PengajuanOwnerResponse = components["schemas"]["PengajuanOwnerResponse"];

const skemaOnboarding = z.object({
  nama_ktp: z.string().trim().min(2, "Nama sesuai KTP wajib diisi."),
  jenis_pemilik: z.enum(["perorangan", "badan_usaha"]),
  alamat_domisili: z.string().trim().min(5, "Alamat domisili minimal 5 karakter."),
  nomor_wa: z.string().trim().min(8, "Masukkan nomor WhatsApp aktif."),
  nomor_ktp: z
    .string()
    .trim()
    .refine((v) => v === "" || /^\d{16}$/.test(v), "Nomor KTP harus tepat 16 digit angka."),
  nama_properti: z.string().trim().min(2, "Nama properti kos wajib diisi."),
  alamat_properti: z.string().trim().min(5, "Alamat lengkap properti wajib diisi."),
  perkiraan_kamar: z
    .string()
    .trim()
    .regex(/^\d+$/, "Masukkan angka jumlah kamar.")
    .refine(
      (v) => Number(v) >= 1 && Number(v) <= 5000,
      "Jumlah kamar minimal 1 dan maksimal 5000.",
    ),
  kontak_properti: z.string().trim().optional(),
});

type FormOnboarding = z.infer<typeof skemaOnboarding>;

const JUDUL_LANGKAH = [
  "Profil Pemilik",
  "Data Properti",
  "Unggah Dokumen",
  "Tinjau & Kirim",
] as const;

const INFO_STATUS: Record<string, { label: string; varian: VarianLencana; ringkas: string }> = {
  menunggu_review: {
    label: "Menunggu Review",
    varian: "emas",
    ringkas: "Pengajuan Anda sudah masuk antrean tinjau tim verifikasi platform.",
  },
  sedang_ditinjau: {
    label: "Sedang Ditinjau",
    varian: "emas",
    ringkas: "Tim verifikasi sedang memeriksa identitas dan dokumen kepemilikan kos Anda.",
  },
  ditolak: {
    label: "Ditolak",
    varian: "bahaya",
    ringkas: "Pengajuan tidak dapat disetujui. Periksa alasan penolakan di bawah ini.",
  },
  disetujui: {
    label: "Disetujui",
    varian: "sukses",
    ringkas: "Selamat! Workspace pemilik kos Anda sudah aktif dan siap digunakan.",
  },
};

function kelompokkanDokumen(docs: DokumenPengajuanItem[]) {
  return {
    pas_foto: docs.filter((d) => d.jenis === "pas_foto"),
    ktp: docs.filter((d) => d.jenis === "ktp"),
    foto_depan: docs.filter((d) => d.jenis === "foto_depan"),
    bukti_kepemilikan: docs.filter((d) => d.jenis === "bukti_kepemilikan"),
  };
}

function TampilanStatusPengajuan({ pengajuan }: { pengajuan: PengajuanOwnerResponse }) {
  const { muatUlangProfil } = useAuth();
  const { tampilkan } = useToast();
  const [menyegarkan, setMenyegarkan] = useState(false);

  const info = INFO_STATUS[pengajuan.status] ?? {
    label: pengajuan.status,
    varian: "netral" as const,
    ringkas: "Status pengajuan Anda tercatat di sistem.",
  };

  const segarkanAksesOwner = async () => {
    setMenyegarkan(true);
    try {
      await muatUlangProfil();
      tampilkan("Daftar mode akses telah diperbarui.", "sukses");
    } catch (err) {
      tampilkan(pesanGalatAman(err), "galat");
    } finally {
      setMenyegarkan(false);
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-xl font-semibold tracking-tight text-[var(--color-teks)] sm:text-2xl">
            Status Pendaftaran Pemilik Kos
          </h1>
          <p className="mt-1 text-sm text-[var(--color-teks-sekunder)]">{info.ringkas}</p>
        </div>
        <Lencana varian={info.varian}>{info.label}</Lencana>
      </div>

      {pengajuan.status === "ditolak" && pengajuan.alasan_keputusan ? (
        <Kartu>
          <p className="text-xs font-semibold uppercase tracking-wide text-[var(--color-bahaya)]">
            Alasan Penolakan
          </p>
          <p className="mt-1 text-sm text-[var(--color-teks)]">{pengajuan.alasan_keputusan}</p>
        </Kartu>
      ) : null}

      {pengajuan.status === "disetujui" ? (
        <Kartu>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="text-sm text-[var(--color-teks)]">
              Workspace Anda telah aktif. Beralih ke mode Pemilik di halaman Profil atau Beranda
              untuk mulai mengelola properti.
            </p>
            <div className="flex flex-wrap gap-2">
              <Tombol memuat={menyegarkan} onClick={() => void segarkanAksesOwner()}>
                Perbarui Mode Akses
              </Tombol>
              <Link
                to="/profil"
                className="inline-flex min-h-11 items-center rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-4 py-2 text-sm font-medium text-[var(--color-teks)] hover:bg-[var(--color-permukaan-halus)]"
              >
                Buka Profil &amp; Aktifkan 2FA
              </Link>
            </div>
          </div>
        </Kartu>
      ) : null}

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
        <Kartu judul="Ringkasan Pemilik">
          <dl className="space-y-2.5 text-sm">
            <div>
              <dt className="text-xs text-[var(--color-teks-sekunder)]">Nama sesuai KTP</dt>
              <dd className="font-medium text-[var(--color-teks)]">{pengajuan.nama_ktp}</dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--color-teks-sekunder)]">Jenis Pemilik</dt>
              <dd className="font-medium capitalize text-[var(--color-teks)]">
                {pengajuan.jenis_pemilik.replace("_", " ")}
              </dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--color-teks-sekunder)]">Nomor WhatsApp</dt>
              <dd className="font-medium tabular-nums text-[var(--color-teks)]">
                {pengajuan.nomor_wa}
              </dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--color-teks-sekunder)]">Nomor KTP</dt>
              <dd className="font-medium text-[var(--color-teks)]">
                {pengajuan.ktp_terisi ? "Tersimpan terenkripsi (16 digit)" : "Belum diisi"}
              </dd>
            </div>
          </dl>
        </Kartu>

        <Kartu judul="Ringkasan Properti">
          <dl className="space-y-2.5 text-sm">
            <div>
              <dt className="text-xs text-[var(--color-teks-sekunder)]">Nama Properti Kos</dt>
              <dd className="font-medium text-[var(--color-teks)]">{pengajuan.nama_properti}</dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--color-teks-sekunder)]">Alamat Properti</dt>
              <dd className="font-medium text-[var(--color-teks)]">{pengajuan.alamat_properti}</dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--color-teks-sekunder)]">Perkiraan Kamar</dt>
              <dd className="font-medium tabular-nums text-[var(--color-teks)]">
                {pengajuan.perkiraan_kamar} kamar
              </dd>
            </div>
            <div>
              <dt className="text-xs text-[var(--color-teks-sekunder)]">Dokumen Terunggah</dt>
              <dd className="font-medium tabular-nums text-[var(--color-teks)]">
                {pengajuan.dokumen.length} berkas
              </dd>
            </div>
          </dl>
        </Kartu>
      </div>
    </div>
  );
}

function WizardOnboarding({
  pengajuanAwal,
  pengajuanTerkini,
  onPerbaruiCache,
  onMuatUlang,
}: {
  pengajuanAwal: PengajuanOwnerResponse | null;
  pengajuanTerkini: PengajuanOwnerResponse | null;
  onPerbaruiCache: (data: PengajuanOwnerResponse) => void;
  onMuatUlang: () => Promise<void>;
}) {
  const { api } = useAuth();
  const { tampilkan } = useToast();

  const [langkah, setLangkah] = useState<number>(1);
  const [sedangSimpan, setSedangSimpan] = useState(false);
  const [sedangKirim, setSedangKirim] = useState(false);
  const [dialogKirim, setDialogKirim] = useState(false);
  const [galatUmum, setGalatUmum] = useState<string | null>(null);

  const form = useForm<FormOnboarding>({
    resolver: zodResolver(skemaOnboarding),
    defaultValues: {
      nama_ktp: pengajuanAwal?.nama_ktp ?? "",
      jenis_pemilik: pengajuanAwal?.jenis_pemilik === "badan_usaha" ? "badan_usaha" : "perorangan",
      alamat_domisili: pengajuanAwal?.alamat_domisili ?? "",
      nomor_wa: pengajuanAwal?.nomor_wa ?? "",
      nomor_ktp: "",
      nama_properti: pengajuanAwal?.nama_properti ?? "",
      alamat_properti: pengajuanAwal?.alamat_properti ?? "",
      perkiraan_kamar: String(pengajuanAwal?.perkiraan_kamar || 10),
      kontak_properti: pengajuanAwal?.kontak_properti ?? "",
    },
  });

  const pengajuanAktif = pengajuanTerkini ?? pengajuanAwal;
  const ktpSudahTersimpan = Boolean(pengajuanAktif?.ktp_terisi);
  const grupDok = kelompokkanDokumen(pengajuanAktif?.dokumen ?? []);

  const simpanDrafKeServer = async (nilai: FormOnboarding): Promise<boolean> => {
    setGalatUmum(null);
    setSedangSimpan(true);
    try {
      const hasil = await api
        .PUT("/api/v1/onboarding/owner/draf", {
          body: {
            nama_ktp: nilai.nama_ktp,
            jenis_pemilik: nilai.jenis_pemilik,
            alamat_domisili: nilai.alamat_domisili,
            nomor_wa: nilai.nomor_wa,
            nomor_ktp: nilai.nomor_ktp ? nilai.nomor_ktp : undefined,
            nama_properti: nilai.nama_properti,
            alamat_properti: nilai.alamat_properti,
            perkiraan_kamar: Number(nilai.perkiraan_kamar) || 0,
            kontak_properti: nilai.kontak_properti || undefined,
          },
        })
        .then(unwrapApi);

      onPerbaruiCache(hasil);
      if (hasil.ktp_terisi) {
        form.setValue("nomor_ktp", "");
      }
      tampilkan("Draf pendaftaran disimpan.", "sukses");
      return true;
    } catch (err) {
      setGalatUmum(pesanGalatAman(err));
      return false;
    } finally {
      setSedangSimpan(false);
    }
  };

  const lanjutDariLangkah1 = async () => {
    const sah = await form.trigger([
      "nama_ktp",
      "jenis_pemilik",
      "alamat_domisili",
      "nomor_wa",
      "nomor_ktp",
    ]);
    if (!sah) return;
    const nilaiKtp = form.getValues("nomor_ktp").trim();
    if (!ktpSudahTersimpan && !/^\d{16}$/.test(nilaiKtp)) {
      form.setError("nomor_ktp", {
        type: "manual",
        message: "Nomor KTP wajib diisi 16 digit angka.",
      });
      return;
    }
    setLangkah(2);
  };

  const lanjutDariLangkah2 = async () => {
    const sah = await form.trigger([
      "nama_properti",
      "alamat_properti",
      "perkiraan_kamar",
      "kontak_properti",
    ]);
    if (!sah) return;
    const tersimpan = await simpanDrafKeServer(form.getValues());
    if (tersimpan) {
      setLangkah(3);
    }
  };

  const siapKirim =
    grupDok.pas_foto.length >= 1 &&
    grupDok.ktp.length >= 1 &&
    grupDok.foto_depan.length >= 1 &&
    grupDok.bukti_kepemilikan.length >= 1 &&
    ktpSudahTersimpan;

  const kirimPengajuan = async () => {
    setGalatUmum(null);
    setSedangKirim(true);
    try {
      const hasil = await api.POST("/api/v1/onboarding/owner/kirim").then(unwrapApi);
      onPerbaruiCache(hasil);
      setDialogKirim(false);
      tampilkan("Pengajuan pemilik kos berhasil dikirim untuk ditinjau.", "sukses");
    } catch (err) {
      setDialogKirim(false);
      setGalatUmum(pesanGalatAman(err));
    } finally {
      setSedangKirim(false);
    }
  };

  const nilaiPantau = useWatch({ control: form.control });

  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h1 className="text-xl font-semibold tracking-tight text-[var(--color-teks)] sm:text-2xl">
            Daftar sebagai Pemilik Kos
          </h1>
          <Lencana varian="marun">Langkah {langkah} dari 4</Lencana>
        </div>
        <progress
          className="indekos-progress"
          value={langkah}
          max={4}
          aria-label="Kemajuan pendaftaran pemilik kos"
        />
        <ol className="grid grid-cols-2 gap-2 pt-1 sm:grid-cols-4">
          {JUDUL_LANGKAH.map((judul, idx) => {
            const no = idx + 1;
            const aktif = no === langkah;
            const selesai = no < langkah;
            return (
              <li key={judul}>
                <button
                  type="button"
                  onClick={() => {
                    if (no < langkah) setLangkah(no);
                  }}
                  disabled={no > langkah}
                  className={[
                    "flex min-h-11 w-full items-center gap-2 rounded-lg border px-3 py-2 text-left text-xs font-medium transition-colors",
                    aktif
                      ? "border-[var(--color-marun)] bg-[var(--color-marun-lembut)] text-[var(--color-marun)]"
                      : selesai
                        ? "border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] text-[var(--color-teks)] hover:bg-[var(--color-permukaan-halus)]"
                        : "border-[var(--color-garis)] bg-[var(--color-latar)] text-[var(--color-teks-redup)]",
                  ].join(" ")}
                >
                  <span className="tabular-nums font-semibold">{no}.</span>
                  <span className="truncate">{judul}</span>
                </button>
              </li>
            );
          })}
        </ol>
      </div>

      {pengajuanAktif?.status === "perlu_revisi" ? (
        <Kartu judul="Catatan Revisi dari Tim Verifikasi">
          <div className="space-y-2 text-sm">
            {pengajuanAktif.alasan_keputusan ? (
              <p className="text-[var(--color-teks)]">{pengajuanAktif.alasan_keputusan}</p>
            ) : null}
            {pengajuanAktif.item_revisi && pengajuanAktif.item_revisi.length > 0 ? (
              <ul className="list-disc space-y-1 pl-5 text-[var(--color-peringatan)]">
                {pengajuanAktif.item_revisi.map((item) => (
                  <li key={item}>{item}</li>
                ))}
              </ul>
            ) : null}
          </div>
        </Kartu>
      ) : null}

      {galatUmum ? (
        <div
          role="alert"
          className="rounded-lg border border-red-200 bg-[var(--color-bahaya-lembut)] px-4 py-3 text-sm font-medium text-[var(--color-bahaya)]"
        >
          {galatUmum}
        </div>
      ) : null}

      {langkah === 1 ? (
        <Kartu
          judul="Langkah 1: Profil Pemilik"
          subjudul="Data identitas penanggung jawab workspace."
        >
          <div className="space-y-4">
            <p className="text-xs text-[var(--color-teks-sekunder)]">
              Kolom bertanda{" "}
              <span aria-hidden="true" className="text-[var(--color-bahaya)]">
                *
              </span>{" "}
              wajib diisi.
            </p>

            <KolomIsian
              label="Nama lengkap sesuai KTP"
              autoComplete="name"
              placeholder="Contoh: Budi Santoso"
              required
              galat={form.formState.errors.nama_ktp?.message}
              {...form.register("nama_ktp")}
            />

            <div className="flex flex-col gap-1.5">
              <label
                htmlFor="jenis-pemilik-select"
                className="text-sm font-medium text-[var(--color-teks)]"
              >
                Jenis kepemilikan
                <span aria-hidden="true" className="ml-1 text-[var(--color-bahaya)]">
                  *
                </span>
              </label>
              <select
                id="jenis-pemilik-select"
                className="min-h-11 w-full rounded-lg border border-[var(--color-garis-tegas)] bg-[var(--color-permukaan)] px-3.5 py-2.5 text-base text-[var(--color-teks)]"
                {...form.register("jenis_pemilik")}
              >
                <option value="perorangan">Perorangan</option>
                <option value="badan_usaha">Badan Usaha / PT / CV</option>
              </select>
            </div>

            <KolomIsian
              label="Alamat domisili saat ini"
              autoComplete="street-address"
              placeholder="Jl. Mawar No. 10, Jakarta Selatan"
              required
              galat={form.formState.errors.alamat_domisili?.message}
              {...form.register("alamat_domisili")}
            />

            <KolomIsian
              label="Nomor WhatsApp aktif"
              type="tel"
              inputMode="tel"
              autoComplete="tel"
              placeholder="081234567890"
              required
              galat={form.formState.errors.nomor_wa?.message}
              {...form.register("nomor_wa")}
            />

            <KolomIsian
              label="Nomor Induk Kependudukan (NIK KTP)"
              type="text"
              inputMode="numeric"
              maxLength={16}
              spellCheck={false}
              placeholder={
                ktpSudahTersimpan
                  ? "Tersimpan aman (isi lagi hanya jika mengganti)"
                  : "16 digit angka"
              }
              petunjuk={
                ktpSudahTersimpan
                  ? "Nomor KTP Anda sudah tersimpan terenkripsi. Biarkan kosong jika tidak ingin mengubah."
                  : "Dienkripsi di server dan tidak pernah ditampilkan ulang."
              }
              required={!ktpSudahTersimpan}
              galat={form.formState.errors.nomor_ktp?.message}
              {...form.register("nomor_ktp")}
            />

            <div className="flex flex-wrap justify-end gap-2 pt-2">
              <Tombol stickyMobile onClick={() => void lanjutDariLangkah1()}>
                Lanjut ke Data Properti
              </Tombol>
            </div>
          </div>
        </Kartu>
      ) : null}

      {langkah === 2 ? (
        <Kartu
          judul="Langkah 2: Data Properti Kos"
          subjudul="Informasi awal properti pertama yang akan dikelola."
        >
          <div className="space-y-4">
            <KolomIsian
              label="Nama properti kos"
              placeholder="Contoh: Kos Melati Kemang"
              required
              galat={form.formState.errors.nama_properti?.message}
              {...form.register("nama_properti")}
            />

            <KolomIsian
              label="Alamat lengkap properti"
              placeholder="Jl. Melati No. 5, Kemang, Jakarta Selatan"
              required
              galat={form.formState.errors.alamat_properti?.message}
              {...form.register("alamat_properti")}
            />

            <KolomIsian
              label="Perkiraan jumlah kamar"
              type="text"
              inputMode="numeric"
              placeholder="12"
              required
              galat={form.formState.errors.perkiraan_kamar?.message}
              {...form.register("perkiraan_kamar")}
            />

            <KolomIsian
              label="Kontak pengelola properti (opsional)"
              type="tel"
              inputMode="tel"
              placeholder="0812..."
              galat={form.formState.errors.kontak_properti?.message}
              {...form.register("kontak_properti")}
            />

            <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
              <Tombol varian="sekunder" onClick={() => setLangkah(1)}>
                Kembali
              </Tombol>
              <div className="flex flex-wrap gap-2">
                <Tombol
                  varian="sekunder"
                  memuat={sedangSimpan}
                  onClick={() => void simpanDrafKeServer(form.getValues())}
                >
                  Simpan Draf
                </Tombol>
                <Tombol
                  stickyMobile
                  memuat={sedangSimpan}
                  onClick={() => void lanjutDariLangkah2()}
                >
                  Simpan &amp; Lanjut Unggah Dokumen
                </Tombol>
              </div>
            </div>
          </div>
        </Kartu>
      ) : null}

      {langkah === 3 ? (
        <Kartu
          judul="Langkah 3: Unggah Dokumen Verifikasi"
          subjudul="Foto dikompresi otomatis sebelum diunggah (maks. 5 MB per berkas; JPEG, PNG, atau PDF)."
        >
          <div className="space-y-4">
            <UnggahDokumenField
              jenis="pas_foto"
              judul="Pas Foto / Swafoto Pemilik"
              deskripsi="Foto wajah jelas milik penanggung jawab yang terdaftar pada KTP."
              dokumenSaatIni={grupDok.pas_foto}
              onDiperbarui={onMuatUlang}
            />

            <UnggahDokumenField
              jenis="ktp"
              judul="Foto KTP Asli"
              deskripsi="Pastikan NIK dan nama pada KTP terbaca jelas tanpa pantulan cahaya."
              dokumenSaatIni={grupDok.ktp}
              onDiperbarui={onMuatUlang}
            />

            <UnggahDokumenField
              jenis="foto_depan"
              judul="Foto Tampak Depan Properti Kos"
              deskripsi="Menampilkan bangunan atau papan nama properti dari bagian depan."
              dokumenSaatIni={grupDok.foto_depan}
              onDiperbarui={onMuatUlang}
            />

            <UnggahDokumenField
              jenis="bukti_kepemilikan"
              judul="Bukti Kepemilikan / Kuasa Kelola (1–5 berkas)"
              deskripsi="Dapat berupa SHM, PBB tahun terakhir, atau surat kuasa pengelolaan."
              dokumenSaatIni={grupDok.bukti_kepemilikan}
              banyak
              maksBanyak={5}
              onDiperbarui={onMuatUlang}
            />

            <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
              <Tombol varian="sekunder" onClick={() => setLangkah(2)}>
                Kembali
              </Tombol>
              <Tombol stickyMobile onClick={() => setLangkah(4)}>
                Lanjut ke Tinjau &amp; Kirim
              </Tombol>
            </div>
          </div>
        </Kartu>
      ) : null}

      {langkah === 4 ? (
        <Kartu
          judul="Langkah 4: Tinjau &amp; Kirim Pengajuan"
          subjudul="Periksa kembali data dan kelengkapan berkas sebelum dikirim ke tim verifikasi."
        >
          <div className="space-y-5">
            <dl className="grid grid-cols-1 gap-3 rounded-xl border border-[var(--color-garis)] bg-[var(--color-latar)] p-4 text-sm sm:grid-cols-2">
              <div>
                <dt className="text-xs text-[var(--color-teks-sekunder)]">Nama Pemilik (KTP)</dt>
                <dd className="font-medium text-[var(--color-teks)]">{nilaiPantau.nama_ktp}</dd>
              </div>
              <div>
                <dt className="text-xs text-[var(--color-teks-sekunder)]">Nomor WhatsApp</dt>
                <dd className="font-medium tabular-nums text-[var(--color-teks)]">
                  {nilaiPantau.nomor_wa}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-[var(--color-teks-sekunder)]">Properti Kos</dt>
                <dd className="font-medium text-[var(--color-teks)]">
                  {nilaiPantau.nama_properti}
                </dd>
              </div>
              <div>
                <dt className="text-xs text-[var(--color-teks-sekunder)]">Perkiraan Kamar</dt>
                <dd className="font-medium tabular-nums text-[var(--color-teks)]">
                  {nilaiPantau.perkiraan_kamar} kamar
                </dd>
              </div>
            </dl>

            <div className="space-y-2">
              <p className="text-xs font-semibold uppercase tracking-wide text-[var(--color-teks-sekunder)]">
                Checklist Kelengkapan Berkas
              </p>
              <ul className="grid grid-cols-1 gap-2 sm:grid-cols-2">
                {[
                  { label: "Pas Foto Pemilik", ok: grupDok.pas_foto.length >= 1 },
                  { label: "Foto KTP", ok: grupDok.ktp.length >= 1 },
                  { label: "Foto Depan Kos", ok: grupDok.foto_depan.length >= 1 },
                  {
                    label: "Bukti Kepemilikan (min. 1)",
                    ok: grupDok.bukti_kepemilikan.length >= 1,
                  },
                ].map((c) => (
                  <li
                    key={c.label}
                    className="flex items-center justify-between gap-2 rounded-lg border border-[var(--color-garis)] px-3 py-2 text-xs"
                  >
                    <span className="font-medium text-[var(--color-teks)]">{c.label}</span>
                    <Lencana varian={c.ok ? "sukses" : "peringatan"}>
                      {c.ok ? "Lengkap" : "Belum"}
                    </Lencana>
                  </li>
                ))}
              </ul>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
              <Tombol varian="sekunder" onClick={() => setLangkah(3)}>
                Kembali ke Dokumen
              </Tombol>
              <Tombol stickyMobile disabled={!siapKirim} onClick={() => setDialogKirim(true)}>
                Kirim Pengajuan
              </Tombol>
            </div>
          </div>
        </Kartu>
      ) : null}

      <Dialog
        terbuka={dialogKirim}
        onTutup={() => setDialogKirim(false)}
        judul="Kirim Pengajuan Verifikasi?"
      >
        <div className="space-y-4">
          <p className="text-sm text-[var(--color-teks-sekunder)]">
            Pastikan seluruh data pemilik dan dokumen properti sudah benar. Selama proses
            peninjauan, pengajuan tidak dapat diubah hingga keputusan selesai.
          </p>
          <div className="flex flex-wrap justify-end gap-2">
            <Tombol varian="sekunder" onClick={() => setDialogKirim(false)}>
              Periksa Lagi
            </Tombol>
            <Tombol memuat={sedangKirim} onClick={() => void kirimPengajuan()}>
              Ya, Kirim Sekarang
            </Tombol>
          </div>
        </div>
      </Dialog>
    </div>
  );
}

export function HalamanDaftarPemilik() {
  const { api, sesi } = useAuth();
  const queryClient = useQueryClient();

  const queryOnboarding = useQuery({
    queryKey: ["onboarding", "owner"],
    queryFn: async () => {
      try {
        return await api.GET("/api/v1/onboarding/owner").then(unwrapApi);
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          return null;
        }
        throw err;
      }
    },
  });

  if (sesi?.pengguna.emailTerverifikasi === false) {
    return (
      <Kartu judul="Verifikasi Email Diperlukan">
        <div className="space-y-3 text-sm">
          <p className="text-[var(--color-teks-sekunder)]">
            Email akun Anda belum terverifikasi. Selesaikan verifikasi email terlebih dahulu sebelum
            mengajukan pendaftaran pemilik kos.
          </p>
          <Link
            to="/profil"
            className="inline-flex min-h-11 items-center rounded-lg border border-[var(--color-garis-tegas)] px-4 py-2 text-sm font-medium text-[var(--color-teks)] hover:bg-[var(--color-permukaan-halus)]"
          >
            Kembali ke Profil
          </Link>
        </div>
      </Kartu>
    );
  }

  if (queryOnboarding.isPending) {
    return <Memuat keterangan="Memuat data pendaftaran pemilik kos..." />;
  }

  if (queryOnboarding.isError) {
    return (
      <Kartu judul="Gagal Memuat Pendaftaran">
        <div className="space-y-3">
          <p className="text-sm text-[var(--color-bahaya)]">
            {pesanGalatAman(queryOnboarding.error)}
          </p>
          <Tombol varian="sekunder" onClick={() => void queryOnboarding.refetch()}>
            Coba Lagi
          </Tombol>
        </div>
      </Kartu>
    );
  }

  const pengajuan = queryOnboarding.data;

  if (pengajuan && pengajuan.status !== "draf" && pengajuan.status !== "perlu_revisi") {
    return <TampilanStatusPengajuan pengajuan={pengajuan} />;
  }

  return (
    <WizardOnboarding
      pengajuanAwal={pengajuan}
      pengajuanTerkini={pengajuan}
      onPerbaruiCache={(dataBaru) => {
        queryClient.setQueryData(["onboarding", "owner"], dataBaru);
      }}
      onMuatUlang={async () => {
        await queryClient.invalidateQueries({ queryKey: ["onboarding", "owner"] });
      }}
    />
  );
}
