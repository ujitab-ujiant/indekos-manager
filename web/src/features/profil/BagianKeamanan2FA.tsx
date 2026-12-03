import { zodResolver } from "@hookform/resolvers/zod";
import QRCode from "qrcode";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { Kartu } from "@/components/ui/Kartu";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Lencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { useToast } from "@/components/ui/Toast";
import { useAuth } from "@/features/auth/authContext";
import { usePlatformConfig } from "@/features/platform/usePlatformConfig";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";

const skemaKonfirmasi = z.object({
  kode: z
    .string()
    .trim()
    .regex(/^\d{6}$/, "Masukkan 6 digit angka dari aplikasi autentikator."),
});

type FormKonfirmasi = z.infer<typeof skemaKonfirmasi>;

interface DataDaftarTOTP {
  secret: string;
  urlOtpauth: string;
  qrDataUrl: string | null;
}

export function BagianKeamanan2FA() {
  const { api, sesi, muatUlangProfil } = useAuth();
  const { config } = usePlatformConfig();
  const { tampilkan } = useToast();
  const namaMerek = config.branding.nama || import.meta.env.VITE_APP_BRAND_NAME || "Indekos";

  const [sedangDaftar, setSedangDaftar] = useState(false);
  const [dataDaftar, setDataDaftar] = useState<DataDaftarTOTP | null>(null);
  const [kodeCadangan, setKodeCadangan] = useState<string[] | null>(null);
  const [galat, setGalat] = useState<string | null>(null);

  const totpAktif = Boolean(sesi?.pengguna.totpAktif);
  const wajib2FA =
    Boolean(sesi?.pengguna.peranPlatform) ||
    Boolean(sesi?.keanggotaan?.some((k) => k.peran_sistem === "owner"));

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<FormKonfirmasi>({
    resolver: zodResolver(skemaKonfirmasi),
    defaultValues: { kode: "" },
  });

  const mulaiAktivasi = async () => {
    setGalat(null);
    setSedangDaftar(true);
    try {
      const res = await api.POST("/api/v1/me/2fa/daftar").then(unwrapApi);
      let qrDataUrl: string | null = null;
      try {
        qrDataUrl = await QRCode.toDataURL(res.url_otpauth, {
          width: 200,
          margin: 2,
          errorCorrectionLevel: "M",
        });
      } catch {
        qrDataUrl = null;
      }
      setDataDaftar({
        secret: res.secret,
        urlOtpauth: res.url_otpauth,
        qrDataUrl,
      });
      setKodeCadangan(null);
      reset({ kode: "" });
    } catch (err) {
      setGalat(pesanGalatAman(err));
    } finally {
      setSedangDaftar(false);
    }
  };

  const salinTeks = async (teks: string, pesan: string) => {
    try {
      await navigator.clipboard.writeText(teks);
      tampilkan(pesan, "sukses");
    } catch {
      tampilkan("Tidak dapat menyalin otomatis. Salin teks secara manual.", "galat");
    }
  };

  const unduhKodeCadangan = (daftar: string[]) => {
    const isi = [
      `Kode Cadangan 2FA (${namaMerek})`,
      "Simpan di tempat aman. Setiap kode hanya dapat dipakai satu kali.",
      "",
      ...daftar,
      "",
    ].join("\n");
    const blob = new Blob([isi], { type: "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "kode-cadangan-2fa.txt";
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const onKonfirmasi = async (data: FormKonfirmasi) => {
    setGalat(null);
    try {
      const res = await api
        .POST("/api/v1/me/2fa/konfirmasi", {
          body: { kode: data.kode.trim() },
        })
        .then(unwrapApi);

      setKodeCadangan(res.kode_cadangan);
      setDataDaftar(null);
      try {
        await muatUlangProfil();
      } catch {
        // Profil akan tersinkron pada pemuatan berikutnya
      }
      tampilkan("Autentikasi dua langkah (2FA) berhasil diaktifkan.", "sukses");
    } catch (err) {
      setGalat(pesanGalatAman(err));
    }
  };

  return (
    <Kartu
      judul="Keamanan Dua Langkah (2FA TOTP)"
      subjudul="Melindungi akun dengan kode sekali pakai dari aplikasi autentikator."
      aksi={
        <Lencana varian={totpAktif ? "sukses" : wajib2FA ? "peringatan" : "netral"}>
          {totpAktif ? "2FA Aktif" : "Belum Aktif"}
        </Lencana>
      }
    >
      <div className="space-y-4">
        {wajib2FA && !totpAktif ? (
          <div className="rounded-lg border border-amber-200 bg-[var(--color-peringatan-lembut)] px-3.5 py-2.5 text-sm text-[var(--color-peringatan)]">
            Akun Pemilik Kos dan Dev Admin wajib mengaktifkan 2FA TOTP sebelum melakukan tindakan
            sensitif.
          </div>
        ) : null}

        {galat ? (
          <div
            role="alert"
            className="rounded-lg border border-red-200 bg-[var(--color-bahaya-lembut)] px-3.5 py-2.5 text-sm font-medium text-[var(--color-bahaya)]"
          >
            {galat}
          </div>
        ) : null}

        {kodeCadangan ? (
          <div className="space-y-3 rounded-xl border border-emerald-200 bg-[var(--color-sukses-lembut)] p-4">
            <div className="space-y-1">
              <p className="text-sm font-semibold text-[var(--color-sukses)]">
                Simpan 8 Kode Cadangan Ini
              </p>
              <p className="text-xs text-[var(--color-teks-sekunder)]">
                Kode cadangan hanya ditampilkan satu kali ini dan berguna bila perangkat
                autentikator Anda tidak tersedia.
              </p>
            </div>

            <ul className="grid grid-cols-2 gap-2 sm:grid-cols-4">
              {kodeCadangan.map((kode) => (
                <li
                  key={kode}
                  className="rounded-lg border border-emerald-200 bg-white px-2.5 py-2 text-center font-mono text-sm font-semibold tabular-nums text-[var(--color-teks)]"
                >
                  {kode}
                </li>
              ))}
            </ul>

            {wajib2FA ? (
              <p className="text-xs font-medium text-[var(--color-teks)]">
                Keluar lalu masuk kembali menggunakan kode 2FA agar izin Pemilik atau Dev Admin
                aktif penuh pada sesi ini.
              </p>
            ) : null}

            <div className="flex flex-wrap gap-2 pt-1">
              <Tombol
                varian="sekunder"
                onClick={() =>
                  void salinTeks(kodeCadangan.join("\n"), "Semua kode cadangan disalin.")
                }
              >
                Salin Semua
              </Tombol>
              <Tombol varian="sekunder" onClick={() => unduhKodeCadangan(kodeCadangan)}>
                Unduh (.txt)
              </Tombol>
              <Tombol varian="halus" onClick={() => setKodeCadangan(null)}>
                Tutup
              </Tombol>
            </div>
          </div>
        ) : null}

        {dataDaftar ? (
          <div className="space-y-4 rounded-xl border border-[var(--color-garis)] bg-[var(--color-latar)] p-4">
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-[auto_1fr] sm:items-start">
              <div className="flex justify-center">
                {dataDaftar.qrDataUrl ? (
                  <div className="rounded-xl border border-[var(--color-garis)] bg-white p-2">
                    <img
                      src={dataDaftar.qrDataUrl}
                      alt="Kode QR aplikasi autentikator 2FA"
                      width={180}
                      height={180}
                      className="h-44 w-44 object-contain"
                    />
                  </div>
                ) : (
                  <div className="flex h-44 w-44 items-center justify-center rounded-xl border border-dashed border-[var(--color-garis-tegas)] bg-white p-3 text-center text-xs text-[var(--color-teks-sekunder)]">
                    Pindai tidak tersedia; gunakan kunci rahasia di samping.
                  </div>
                )}
              </div>

              <div className="min-w-0 space-y-3">
                <div className="space-y-1">
                  <p className="text-sm font-semibold text-[var(--color-teks)]">
                    1. Pindai QR di aplikasi autentikator
                  </p>
                  <p className="text-xs text-[var(--color-teks-sekunder)]">
                    Buka Google Authenticator, Authy, atau 1Password lalu pindai kode QR di samping.
                    Jika tidak dapat memindai, masukkan kunci rahasia secara manual:
                  </p>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                  <code className="break-all rounded-lg border border-[var(--color-garis)] bg-white px-3 py-2 font-mono text-xs font-semibold text-[var(--color-teks)]">
                    {dataDaftar.secret}
                  </code>
                  <Tombol
                    varian="sekunder"
                    onClick={() => void salinTeks(dataDaftar.secret, "Kunci rahasia 2FA disalin.")}
                  >
                    Salin Kunci
                  </Tombol>
                </div>
              </div>
            </div>

            <form
              onSubmit={handleSubmit(onKonfirmasi)}
              noValidate
              className="space-y-3 border-t border-[var(--color-garis)] pt-4"
            >
              <KolomIsian
                label="2. Masukkan kode 6 digit untuk konfirmasi"
                type="text"
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={6}
                spellCheck={false}
                placeholder="123456"
                petunjuk="Masukkan angka 6 digit yang sedang tampil di aplikasi autentikator Anda."
                required
                galat={errors.kode?.message}
                {...register("kode")}
              />

              <div className="flex flex-wrap gap-2">
                <Tombol type="submit" memuat={isSubmitting}>
                  Verifikasi &amp; Aktifkan 2FA
                </Tombol>
                <Tombol
                  varian="sekunder"
                  onClick={() => {
                    setDataDaftar(null);
                    setGalat(null);
                  }}
                >
                  Batal
                </Tombol>
              </div>
            </form>
          </div>
        ) : !totpAktif ? (
          <div className="flex flex-wrap items-center justify-between gap-3">
            <p className="max-w-xl text-sm text-[var(--color-teks-sekunder)]">
              Tambahkan lapisan keamanan kedua sebelum mengelola data penghuni dan keuangan kos.
            </p>
            <Tombol onClick={() => void mulaiAktivasi()} memuat={sedangDaftar}>
              Aktifkan 2FA
            </Tombol>
          </div>
        ) : !kodeCadangan ? (
          <p className="text-sm text-[var(--color-teks-sekunder)]">
            Autentikasi dua langkah TOTP sudah aktif pada akun ini.
          </p>
        ) : null}
      </div>
    </Kartu>
  );
}
