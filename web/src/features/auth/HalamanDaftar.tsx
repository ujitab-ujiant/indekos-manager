import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useLocation } from "react-router-dom";
import { z } from "zod";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Lencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import { useAuth } from "./authContext";
import { KerangkaAuth } from "./KerangkaAuth";
import { KolomKataSandi } from "./KolomKataSandi";

const skemaDaftar = z.object({
  nama: z.string().trim().min(2, "Nama lengkap minimal 2 karakter."),
  email: z.string().trim().email("Masukkan alamat email yang valid."),
  password: z.string().min(8, "Kata sandi minimal 8 karakter."),
});

type FormDaftar = z.infer<typeof skemaDaftar>;

export function HalamanDaftar() {
  const { api } = useAuth();
  const location = useLocation();
  const stateObj =
    typeof location.state === "object" && location.state !== null
      ? (location.state as { pesanKonteks?: unknown })
      : {};
  const pesanKonteks =
    typeof stateObj.pesanKonteks === "string" && stateObj.pesanKonteks
      ? stateObj.pesanKonteks
      : null;
  const [pesanSukses, setPesanSukses] = useState<string | null>(null);
  const [galatUmum, setGalatUmum] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormDaftar>({
    resolver: zodResolver(skemaDaftar),
    defaultValues: { nama: "", email: "", password: "" },
  });

  const onSubmit = async (data: FormDaftar) => {
    setGalatUmum(null);
    try {
      const res = await api
        .POST("/api/v1/auth/daftar", {
          body: {
            nama: data.nama,
            email: data.email,
            password: data.password,
          },
        })
        .then(unwrapApi);
      setPesanSukses(res.pesan);
    } catch (err) {
      setGalatUmum(pesanGalatAman(err));
    }
  };

  if (pesanSukses) {
    return (
      <KerangkaAuth
        judul="Periksa Email Anda"
        subjudul="Langkah terakhir untuk mengaktifkan akun."
        tampilCatatanWajib={false}
      >
        <div className="space-y-4">
          <Lencana varian="sukses">Pendaftaran Diterima</Lencana>
          <p className="text-sm text-[var(--color-teks)]">{pesanSukses}</p>
          <p className="text-xs text-[var(--color-teks-sekunder)]">
            Buka tautan verifikasi yang kami kirim ke alamat email Anda (periksa juga folder spam),
            lalu masuk kembali.
          </p>
          <div className="pt-2">
            <Link
              to="/masuk"
              state={location.state}
              className="inline-flex min-h-11 w-full items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2.5 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
            >
              Lanjut ke Layar Masuk
            </Link>
          </div>
        </div>
      </KerangkaAuth>
    );
  }

  return (
    <KerangkaAuth
      judul="Daftar Akun Baru"
      subjudul="Satu akun untuk menghuni kos maupun mengajukan properti sebagai pemilik."
      kaki={
        <p>
          Sudah punya akun?{" "}
          <Link
            to="/masuk"
            state={location.state}
            className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
          >
            Masuk di sini
          </Link>
        </p>
      }
    >
      <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-4">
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
          label="Nama lengkap"
          type="text"
          autoComplete="name"
          enterKeyHint="next"
          placeholder="Nama lengkap Anda"
          required
          galat={errors.nama?.message}
          {...register("nama")}
        />

        <KolomIsian
          label="Alamat email"
          type="email"
          autoComplete="username"
          spellCheck={false}
          enterKeyHint="next"
          placeholder="nama@contoh.id"
          petunjuk="Tautan verifikasi akun akan dikirim ke alamat ini."
          required
          galat={errors.email?.message}
          {...register("email")}
        />

        <KolomKataSandi
          label="Kata sandi"
          autoComplete="new-password"
          enterKeyHint="done"
          placeholder="Minimal 8 karakter"
          petunjuk="Gunakan minimal 8 karakter yang sulit ditebak."
          required
          galat={errors.password?.message}
          {...register("password")}
        />

        <Tombol type="submit" penuh memuat={isSubmitting}>
          Daftar Akun
        </Tombol>
      </form>
    </KerangkaAuth>
  );
}
