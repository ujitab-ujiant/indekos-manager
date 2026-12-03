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

const skemaSetup = z.object({
  token: z.string().trim().min(6, "Token setup wajib diisi."),
  password_baru: z.string().min(8, "Kata sandi minimal 8 karakter."),
});

type FormSetup = z.infer<typeof skemaSetup>;

export function HalamanSetupDevAdmin() {
  const { api } = useAuth();
  const [searchParams] = useSearchParams();
  const tokenUrl = searchParams.get("token")?.trim() ?? "";

  const [pesanSukses, setPesanSukses] = useState<string | null>(null);
  const [galat, setGalat] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormSetup>({
    resolver: zodResolver(skemaSetup),
    defaultValues: { token: tokenUrl, password_baru: "" },
  });

  const onSubmit = async (data: FormSetup) => {
    setGalat(null);
    try {
      const res = await api
        .POST("/api/v1/auth/setup-dev-admin", {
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
      judul="Aktivasi Akun Dev Admin"
      subjudul="Tetapkan kata sandi awal akun pengelola platform."
      tampilCatatanWajib={!pesanSukses}
    >
      {pesanSukses ? (
        <div className="space-y-4">
          <Lencana varian="sukses">Akun Dev Admin Aktif</Lencana>
          <p className="text-sm text-[var(--color-teks)]">{pesanSukses}</p>
          <p className="text-xs text-[var(--color-teks-sekunder)]">
            Setelah masuk, segera aktifkan 2FA TOTP pada halaman Profil untuk mengakses panel Dev
            Admin.
          </p>
          <Link
            to="/masuk"
            className="inline-flex min-h-11 w-full items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2.5 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
          >
            Masuk ke Akun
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
              label="Token aktivasi"
              type="text"
              spellCheck={false}
              placeholder="Tempel token dari CLI create-dev-admin"
              required
              galat={errors.token?.message}
              {...register("token")}
            />
          ) : (
            <input type="hidden" {...register("token")} />
          )}

          <KolomKataSandi
            label="Kata sandi awal"
            autoComplete="new-password"
            enterKeyHint="done"
            placeholder="Minimal 8 karakter"
            required
            galat={errors.password_baru?.message}
            {...register("password_baru")}
          />

          <Tombol type="submit" penuh memuat={isSubmitting}>
            Aktifkan Akun Dev Admin
          </Tombol>
        </form>
      )}
    </KerangkaAuth>
  );
}
