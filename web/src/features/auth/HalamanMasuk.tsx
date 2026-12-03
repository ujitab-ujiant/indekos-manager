import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { z } from "zod";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Tombol } from "@/components/ui/Tombol";
import { useToast } from "@/components/ui/Toast";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import { useAuth } from "./authContext";
import { KerangkaAuth } from "./KerangkaAuth";
import { KolomKataSandi } from "./KolomKataSandi";

const skemaMasuk = z.object({
  pengenal: z.string().trim().min(1, "Masukkan alamat email atau nomor HP terdaftar."),
  password: z.string().min(1, "Kata sandi wajib diisi."),
});

type FormMasuk = z.infer<typeof skemaMasuk>;

const skemaTOTP = z.object({
  kode: z.string().trim().min(6, "Masukkan kode autentikator 6 digit atau kode cadangan."),
});

type FormTOTP = z.infer<typeof skemaTOTP>;

export function HalamanMasuk() {
  const { api, terapkanSesi } = useAuth();
  const { tampilkan } = useToast();
  const navigate = useNavigate();
  const location = useLocation();

  const [tantanganToken, setTantanganToken] = useState<string | null>(null);
  const [pakaiKodeCadangan, setPakaiKodeCadangan] = useState(false);
  const [galatUmum, setGalatUmum] = useState<string | null>(null);

  const stateObj =
    typeof location.state === "object" && location.state !== null
      ? (location.state as { dari?: unknown; pesanKonteks?: unknown })
      : {};
  const tujuan = typeof stateObj.dari === "string" && stateObj.dari ? stateObj.dari : "/";
  const pesanKonteks =
    typeof stateObj.pesanKonteks === "string" && stateObj.pesanKonteks
      ? stateObj.pesanKonteks
      : null;

  const formKredensial = useForm<FormMasuk>({
    resolver: zodResolver(skemaMasuk),
    defaultValues: { pengenal: "", password: "" },
  });

  const form2FA = useForm<FormTOTP>({
    resolver: zodResolver(skemaTOTP),
    defaultValues: { kode: "" },
  });

  const submitKredensial = async (data: FormMasuk) => {
    setGalatUmum(null);
    try {
      const res = await api
        .POST("/api/v1/auth/masuk", {
          body: {
            pengenal: data.pengenal,
            password: data.password,
            kanal: "web",
          },
        })
        .then(unwrapApi);

      if (res.membutuhkan_2fa && res.tantangan_token) {
        setTantanganToken(res.tantangan_token);
        form2FA.reset({ kode: "" });
        return;
      }

      if (res.sesi) {
        await terapkanSesi(res.sesi.access_token, res.sesi.akun);
        tampilkan("Berhasil masuk ke akun Anda.", "sukses");
        navigate(tujuan, { replace: true });
      }
    } catch (err) {
      setGalatUmum(pesanGalatAman(err));
    }
  };

  const submit2FA = async (data: FormTOTP) => {
    if (!tantanganToken) return;
    setGalatUmum(null);
    try {
      const sesi = await api
        .POST("/api/v1/auth/masuk/2fa", {
          body: {
            tantangan_token: tantanganToken,
            kode: data.kode.trim(),
          },
        })
        .then(unwrapApi);

      await terapkanSesi(sesi.access_token, sesi.akun);
      tampilkan("Verifikasi dua langkah berhasil.", "sukses");
      navigate(tujuan, { replace: true });
    } catch (err) {
      setGalatUmum(pesanGalatAman(err));
    }
  };

  if (tantanganToken) {
    return (
      <KerangkaAuth
        judul="Verifikasi Dua Langkah"
        subjudul="Akun ini dilindungi 2FA TOTP. Masukkan kode dari aplikasi autentikator Anda."
        kaki={
          <button
            type="button"
            onClick={() => {
              setTantanganToken(null);
              setGalatUmum(null);
              setPakaiKodeCadangan(false);
            }}
            className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
          >
            Kembali ke layar masuk
          </button>
        }
      >
        <form onSubmit={form2FA.handleSubmit(submit2FA)} noValidate className="space-y-4">
          {galatUmum ? (
            <div
              role="alert"
              className="rounded-lg border border-red-200 bg-[var(--color-bahaya-lembut)] px-3.5 py-2.5 text-sm font-medium text-[var(--color-bahaya)]"
            >
              {galatUmum}
            </div>
          ) : null}

          <KolomIsian
            label={pakaiKodeCadangan ? "Kode cadangan" : "Kode autentikator 6 digit"}
            type="text"
            inputMode={pakaiKodeCadangan ? "text" : "numeric"}
            autoComplete={pakaiKodeCadangan ? "off" : "one-time-code"}
            maxLength={pakaiKodeCadangan ? 16 : 6}
            spellCheck={false}
            placeholder={pakaiKodeCadangan ? "XXXX-XXXX" : "123456"}
            petunjuk={
              pakaiKodeCadangan
                ? "Masukkan salah satu kode cadangan sekali pakai yang Anda simpan."
                : "Buka Google Authenticator, Authy, atau pengelola kata sandi Anda."
            }
            required
            galat={form2FA.formState.errors.kode?.message}
            {...form2FA.register("kode")}
          />

          <div className="space-y-2.5 pt-1">
            <Tombol type="submit" penuh memuat={form2FA.formState.isSubmitting}>
              Verifikasi &amp; Masuk
            </Tombol>
            <Tombol
              type="button"
              varian="sekunder"
              penuh
              onClick={() => {
                setPakaiKodeCadangan((prev) => !prev);
                form2FA.reset({ kode: "" });
                setGalatUmum(null);
              }}
            >
              {pakaiKodeCadangan ? "Kembali ke kode 6 digit" : "Gunakan kode cadangan"}
            </Tombol>
          </div>
        </form>
      </KerangkaAuth>
    );
  }

  return (
    <KerangkaAuth
      judul="Masuk ke Akun"
      subjudul="Kelola properti, kamar, kontrak, dan pembayaran kos dalam satu tempat."
      kaki={
        <div className="space-y-2">
          <p>
            Belum memiliki akun?{" "}
            <Link
              to="/daftar"
              state={location.state}
              className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
            >
              Daftar sekarang
            </Link>
          </p>
          <p>
            Punya tautan undangan staf atau penghuni?{" "}
            <Link
              to="/undangan"
              className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
            >
              Aktivasi undangan
            </Link>
          </p>
        </div>
      }
    >
      <form
        onSubmit={formKredensial.handleSubmit(submitKredensial)}
        noValidate
        className="space-y-4"
      >
        {pesanKonteks ? (
          <div className="rounded-lg border border-[var(--color-emas-garis)] bg-[var(--color-emas-lembut)] px-3.5 py-2.5 text-sm text-[var(--color-emas)]">
            {pesanKonteks}
          </div>
        ) : null}

        {galatUmum ? (
          <div
            role="alert"
            className="rounded-lg border border-red-200 bg-[var(--color-bahaya-lembut)] px-3.5 py-2.5 text-sm font-medium text-[var(--color-bahaya)]"
          >
            {galatUmum}
          </div>
        ) : null}

        <KolomIsian
          label="Email atau nomor HP"
          type="text"
          autoComplete="username"
          spellCheck={false}
          enterKeyHint="next"
          placeholder="nama@contoh.id"
          petunjuk="Gunakan alamat email atau nomor HP terdaftar Anda."
          required
          galat={formKredensial.formState.errors.pengenal?.message}
          {...formKredensial.register("pengenal")}
        />

        <KolomKataSandi
          label="Kata sandi"
          autoComplete="current-password"
          enterKeyHint="done"
          placeholder="Masukkan kata sandi"
          required
          galat={formKredensial.formState.errors.password?.message}
          {...formKredensial.register("password")}
        />

        <div className="flex justify-end">
          <Link
            to="/lupa-password"
            className="inline-flex min-h-11 items-center text-xs font-medium text-[var(--color-marun)] hover:underline"
          >
            Lupa kata sandi?
          </Link>
        </div>

        <Tombol type="submit" penuh memuat={formKredensial.formState.isSubmitting}>
          Masuk
        </Tombol>
      </form>
    </KerangkaAuth>
  );
}
