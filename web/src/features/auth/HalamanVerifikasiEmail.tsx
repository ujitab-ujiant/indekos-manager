import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect, useRef, useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useSearchParams } from "react-router-dom";
import { z } from "zod";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Lencana } from "@/components/ui/Lencana";
import { Memuat } from "@/components/ui/Memuat";
import { Tombol } from "@/components/ui/Tombol";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import { useAuth } from "./authContext";
import { KerangkaAuth } from "./KerangkaAuth";

const skemaToken = z.object({
  token: z.string().trim().min(6, "Masukkan token verifikasi yang sah."),
});

type FormToken = z.infer<typeof skemaToken>;

export function HalamanVerifikasiEmail() {
  const { api } = useAuth();
  const [searchParams] = useSearchParams();
  const tokenUrl = searchParams.get("token")?.trim() ?? "";

  const janjiVerifRef = useRef<{ token: string; promise: Promise<{ pesan: string }> } | null>(null);
  const [sedangProsesAuto, setSedangProsesAuto] = useState(() => Boolean(tokenUrl));
  const [pesanSukses, setPesanSukses] = useState<string | null>(null);
  const [galat, setGalat] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormToken>({
    resolver: zodResolver(skemaToken),
    defaultValues: { token: tokenUrl },
  });

  useEffect(() => {
    if (!tokenUrl) return;
    if (!janjiVerifRef.current || janjiVerifRef.current.token !== tokenUrl) {
      janjiVerifRef.current = {
        token: tokenUrl,
        promise: api
          .POST("/api/v1/auth/verifikasi-email", { body: { token: tokenUrl } })
          .then(unwrapApi),
      };
    }
    let aktif = true;
    void janjiVerifRef.current.promise.then(
      (res) => {
        if (!aktif) return;
        setPesanSukses(res.pesan);
        setGalat(null);
        setSedangProsesAuto(false);
      },
      (err) => {
        if (!aktif) return;
        setGalat(pesanGalatAman(err));
        setSedangProsesAuto(false);
      },
    );
    return () => {
      aktif = false;
    };
  }, [api, tokenUrl]);

  const onSubmitManual = async (data: FormToken) => {
    setGalat(null);
    try {
      const res = await api
        .POST("/api/v1/auth/verifikasi-email", { body: { token: data.token } })
        .then(unwrapApi);
      setPesanSukses(res.pesan);
    } catch (err) {
      setGalat(pesanGalatAman(err));
    }
  };

  if (sedangProsesAuto) {
    return (
      <KerangkaAuth judul="Verifikasi Email" tampilCatatanWajib={false}>
        <Memuat keterangan="Memverifikasi tautan email Anda..." />
      </KerangkaAuth>
    );
  }

  if (pesanSukses) {
    return (
      <KerangkaAuth
        judul="Email Terverifikasi"
        subjudul="Akun Anda sudah aktif dan siap digunakan."
        tampilCatatanWajib={false}
      >
        <div className="space-y-4">
          <Lencana varian="sukses">Berhasil Diverifikasi</Lencana>
          <p className="text-sm text-[var(--color-teks)]">{pesanSukses}</p>
          <Link
            to="/masuk"
            className="inline-flex min-h-11 w-full items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2.5 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
          >
            Masuk ke Akun
          </Link>
        </div>
      </KerangkaAuth>
    );
  }

  return (
    <KerangkaAuth
      judul="Verifikasi Email"
      subjudul="Masukkan atau tempel token verifikasi dari email Anda bila verifikasi otomatis gagal."
      kaki={
        <Link
          to="/masuk"
          className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
        >
          Kembali ke layar masuk
        </Link>
      }
    >
      <form onSubmit={handleSubmit(onSubmitManual)} noValidate className="space-y-4">
        {galat ? (
          <div
            role="alert"
            className="rounded-lg border border-red-200 bg-[var(--color-bahaya-lembut)] px-3.5 py-2.5 text-sm font-medium text-[var(--color-bahaya)]"
          >
            {galat}
          </div>
        ) : null}

        <KolomIsian
          label="Token verifikasi"
          type="text"
          spellCheck={false}
          placeholder="Tempel token verifikasi"
          required
          galat={errors.token?.message}
          {...register("token")}
        />

        <Tombol type="submit" penuh memuat={isSubmitting}>
          Verifikasi Email
        </Tombol>
      </form>
    </KerangkaAuth>
  );
}
