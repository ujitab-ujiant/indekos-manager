import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useSearchParams } from "react-router-dom";
import { z } from "zod";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Lencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import { useAuth } from "./authContext";
import { KerangkaAuth } from "./KerangkaAuth";
import { KolomKataSandi } from "./KolomKataSandi";

const skemaReset = z.object({
  token: z.string().trim().min(6, "Token atur ulang wajib diisi."),
  password_baru: z.string().min(8, "Kata sandi baru minimal 8 karakter."),
});

type FormReset = z.infer<typeof skemaReset>;

export function HalamanResetPassword() {
  const { api } = useAuth();
  const [searchParams] = useSearchParams();
  const tokenUrl = searchParams.get("token")?.trim() ?? "";

  const [pesanSukses, setPesanSukses] = useState<string | null>(null);
  const [galat, setGalat] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormReset>({
    resolver: zodResolver(skemaReset),
    defaultValues: { token: tokenUrl, password_baru: "" },
  });

  const onSubmit = async (data: FormReset) => {
    setGalat(null);
    try {
      const res = await api
        .POST("/api/v1/auth/reset-password", {
          body: {
            token: data.token,
            password_baru: data.password_baru,
          },
        })
        .then(unwrapApi);
      setPesanSukses(res.pesan);
    } catch (err) {
      setGalat(pesanGalatAman(err));
    }
  };

  return (
    <KerangkaAuth
      judul="Atur Ulang Kata Sandi"
      subjudul="Buat kata sandi baru untuk mengamankan kembali akun Anda."
      tampilCatatanWajib={!pesanSukses}
      kaki={
        <Link
          to="/masuk"
          className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
        >
          Kembali ke layar masuk
        </Link>
      }
    >
      {pesanSukses ? (
        <div className="space-y-4">
          <Lencana varian="sukses">Kata Sandi Diperbarui</Lencana>
          <p className="text-sm text-[var(--color-teks)]">{pesanSukses}</p>
          <Link
            to="/masuk"
            className="inline-flex min-h-11 w-full items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2.5 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
          >
            Masuk dengan Kata Sandi Baru
          </Link>
        </div>
      ) : (
        <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-4">
          {galat ? (
            <div
              role="alert"
              className="rounded-lg border border-red-200 bg-[var(--color-bahaya-lembut)] px-3.5 py-2.5 text-sm font-medium text-[var(--color-bahaya)]"
            >
              {galat}
            </div>
          ) : null}

          {!tokenUrl ? (
            <KolomIsian
              label="Token atur ulang"
              type="text"
              spellCheck={false}
              placeholder="Tempel token dari email"
              required
              galat={errors.token?.message}
              {...register("token")}
            />
          ) : (
            <input type="hidden" {...register("token")} />
          )}

          <KolomKataSandi
            label="Kata sandi baru"
            autoComplete="new-password"
            enterKeyHint="done"
            placeholder="Minimal 8 karakter"
            petunjuk="Gunakan minimal 8 karakter yang belum pernah dipakai sebelumnya."
            required
            galat={errors.password_baru?.message}
            {...register("password_baru")}
          />

          <Tombol type="submit" penuh memuat={isSubmitting}>
            Simpan Kata Sandi Baru
          </Tombol>
        </form>
      )}
    </KerangkaAuth>
  );
}
