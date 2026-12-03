import { zodResolver } from "@hookform/resolvers/zod";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link } from "react-router-dom";
import { z } from "zod";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Lencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import { useAuth } from "./authContext";
import { KerangkaAuth } from "./KerangkaAuth";

const skemaLupa = z.object({
  email: z.string().trim().email("Masukkan alamat email yang valid."),
});

type FormLupa = z.infer<typeof skemaLupa>;

export function HalamanLupaPassword() {
  const { api } = useAuth();
  const [pesanSukses, setPesanSukses] = useState<string | null>(null);
  const [galat, setGalat] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormLupa>({
    resolver: zodResolver(skemaLupa),
    defaultValues: { email: "" },
  });

  const onSubmit = async (data: FormLupa) => {
    setGalat(null);
    try {
      const res = await api
        .POST("/api/v1/auth/lupa-password", { body: { email: data.email } })
        .then(unwrapApi);
      setPesanSukses(res.pesan);
    } catch (err) {
      setGalat(pesanGalatAman(err));
    }
  };

  return (
    <KerangkaAuth
      judul="Lupa Kata Sandi"
      subjudul="Kami akan mengirim tautan atur ulang kata sandi ke alamat email terdaftar Anda."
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
          <Lencana varian="sukses">Permintaan Diproses</Lencana>
          <p className="text-sm text-[var(--color-teks)]">{pesanSukses}</p>
          <Link
            to="/masuk"
            className="inline-flex min-h-11 w-full items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2.5 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
          >
            Kembali ke Layar Masuk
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

          <KolomIsian
            label="Alamat email"
            type="email"
            autoComplete="username"
            spellCheck={false}
            placeholder="nama@contoh.id"
            required
            galat={errors.email?.message}
            {...register("email")}
          />

          <Tombol type="submit" penuh memuat={isSubmitting}>
            Kirim Tautan Atur Ulang
          </Tombol>
        </form>
      )}
    </KerangkaAuth>
  );
}
