import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { z } from "zod";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Lencana } from "@/components/ui/Lencana";
import { Memuat } from "@/components/ui/Memuat";
import { Tombol } from "@/components/ui/Tombol";
import { useToast } from "@/components/ui/Toast";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import { useAuth } from "./authContext";
import { KerangkaAuth } from "./KerangkaAuth";
import { KolomKataSandi } from "./KolomKataSandi";

const skemaCariToken = z.object({
  tokenInput: z.string().trim().min(6, "Masukkan token undangan."),
});

const skemaTerima = z.object({
  password: z
    .string()
    .refine((v) => v.length === 0 || v.length >= 8, "Kata sandi minimal 8 karakter bila diisi."),
});

const LABEL_STATUS: Record<string, string> = {
  menunggu: "Menunggu Konfirmasi",
  diterima: "Sudah Diterima",
  dicabut: "Dicabut",
  kedaluwarsa: "Kedaluwarsa",
};

export function HalamanUndangan() {
  const { api, terautentikasi, muatUlangProfil } = useAuth();
  const { tampilkan } = useToast();
  const navigate = useNavigate();
  const [searchParams, setSearchParams] = useSearchParams();
  const token = searchParams.get("token")?.trim() ?? "";

  const [galatTerima, setGalatTerima] = useState<string | null>(null);
  const [pesanSukses, setPesanSukses] = useState<string | null>(null);

  const formCari = useForm<z.infer<typeof skemaCariToken>>({
    resolver: zodResolver(skemaCariToken),
    defaultValues: { tokenInput: token },
  });

  const formTerima = useForm<z.infer<typeof skemaTerima>>({
    resolver: zodResolver(skemaTerima),
    defaultValues: { password: "" },
  });

  const queryUndangan = useQuery({
    queryKey: ["undangan", "cek", token],
    enabled: Boolean(token),
    queryFn: () =>
      api
        .GET("/api/v1/undangan/cek", {
          params: { query: { token } },
        })
        .then(unwrapApi),
  });

  const onCariToken = (data: z.infer<typeof skemaCariToken>) => {
    setSearchParams({ token: data.tokenInput });
  };

  const onTerima = async (data: z.infer<typeof skemaTerima>) => {
    if (!token) return;
    setGalatTerima(null);
    try {
      const res = await api
        .POST("/api/v1/undangan/terima", {
          body: {
            token,
            password: data.password.trim() || undefined,
          },
        })
        .then(unwrapApi);

      if (terautentikasi) {
        await muatUlangProfil();
        tampilkan(res.pesan, "sukses");
        navigate("/profil", { replace: true });
        return;
      }

      setPesanSukses(res.pesan);
    } catch (err) {
      setGalatTerima(pesanGalatAman(err));
    }
  };

  if (!token) {
    return (
      <KerangkaAuth
        judul="Aktivasi Undangan"
        subjudul="Tempel kode atau token undangan yang Anda terima dari pengelola kos."
        kaki={
          <Link
            to="/masuk"
            className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
          >
            Kembali ke layar masuk
          </Link>
        }
      >
        <form onSubmit={formCari.handleSubmit(onCariToken)} noValidate className="space-y-4">
          <KolomIsian
            label="Token undangan"
            type="text"
            spellCheck={false}
            placeholder="Tempel token undangan"
            required
            galat={formCari.formState.errors.tokenInput?.message}
            {...formCari.register("tokenInput")}
          />
          <Tombol type="submit" penuh>
            Periksa Undangan
          </Tombol>
        </form>
      </KerangkaAuth>
    );
  }

  if (pesanSukses) {
    return (
      <KerangkaAuth
        judul="Undangan Diterima"
        subjudul="Keanggotaan workspace Anda sudah aktif."
        tampilCatatanWajib={false}
      >
        <div className="space-y-4">
          <Lencana varian="sukses">Berhasil Bergabung</Lencana>
          <p className="text-sm text-[var(--color-teks)]">{pesanSukses}</p>
          <Link
            to="/masuk"
            className="inline-flex min-h-11 w-full items-center justify-center rounded-lg bg-[var(--color-marun)] px-4 py-2.5 text-sm font-medium text-white hover:bg-[var(--color-marun-hover)]"
          >
            Masuk ke Workspace
          </Link>
        </div>
      </KerangkaAuth>
    );
  }

  return (
    <KerangkaAuth
      judul="Aktivasi Undangan"
      subjudul="Periksa rincian undangan sebelum menerima keanggotaan."
      tampilCatatanWajib={false}
      kaki={
        <Link
          to="/masuk"
          className="inline-flex min-h-11 items-center font-medium text-[var(--color-marun)] hover:underline"
        >
          Masuk dengan akun lain
        </Link>
      }
    >
      {queryUndangan.isPending ? (
        <Memuat keterangan="Memeriksa undangan..." />
      ) : queryUndangan.isError ? (
        <div className="space-y-4">
          <Lencana varian="bahaya">Undangan Tidak Valid</Lencana>
          <p className="text-sm text-[var(--color-teks)]">{pesanGalatAman(queryUndangan.error)}</p>
          <Tombol varian="sekunder" penuh onClick={() => setSearchParams({})}>
            Masukkan Token Lain
          </Tombol>
        </div>
      ) : !queryUndangan.data.sah ? (
        <div className="space-y-4">
          <Lencana varian="bahaya">
            {LABEL_STATUS[queryUndangan.data.status] ?? queryUndangan.data.status}
          </Lencana>
          <p className="text-sm text-[var(--color-teks)]">
            Undangan untuk{" "}
            <span className="font-semibold">{queryUndangan.data.workspace_nama}</span> tidak dapat
            digunakan lagi ({LABEL_STATUS[queryUndangan.data.status] ?? queryUndangan.data.status}).
          </p>
          <Link
            to="/masuk"
            className="inline-flex min-h-11 w-full items-center justify-center rounded-lg border border-[var(--color-garis-tegas)] px-4 py-2.5 text-sm font-medium text-[var(--color-teks)] hover:bg-[var(--color-permukaan-halus)]"
          >
            Kembali ke Layar Masuk
          </Link>
        </div>
      ) : (
        <form onSubmit={formTerima.handleSubmit(onTerima)} noValidate className="space-y-4">
          <div className="space-y-2 rounded-lg border border-[var(--color-garis)] bg-[var(--color-latar)] p-3.5 text-sm">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-xs text-[var(--color-teks-sekunder)]">Workspace</span>
              <span className="font-semibold text-[var(--color-teks)]">
                {queryUndangan.data.workspace_nama}
              </span>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-xs text-[var(--color-teks-sekunder)]">Ditujukan untuk</span>
              <span className="font-medium text-[var(--color-teks)]">
                {queryUndangan.data.tujuan_nama}
              </span>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-xs text-[var(--color-teks-sekunder)]">Peran</span>
              <Lencana varian="marun">
                {queryUndangan.data.peran_label ||
                  (queryUndangan.data.jenis === "staf" ? "Staf Properti" : "Penghuni")}
              </Lencana>
            </div>
          </div>

          {galatTerima ? (
            <div
              role="alert"
              className="rounded-lg border border-red-200 bg-[var(--color-bahaya-lembut)] px-3.5 py-2.5 text-sm font-medium text-[var(--color-bahaya)]"
            >
              {galatTerima}
            </div>
          ) : null}

          {!terautentikasi ? (
            <KolomKataSandi
              label="Kata sandi baru (bila belum punya akun)"
              autoComplete="new-password"
              placeholder="Minimal 8 karakter (opsional jika akun sudah ada)"
              petunjuk="Jika Anda sudah memiliki akun terdaftar, biarkan kosong atau masuk terlebih dahulu."
              galat={formTerima.formState.errors.password?.message}
              {...formTerima.register("password")}
            />
          ) : null}

          <Tombol type="submit" penuh memuat={formTerima.formState.isSubmitting}>
            Terima Undangan
          </Tombol>
        </form>
      )}
    </KerangkaAuth>
  );
}
