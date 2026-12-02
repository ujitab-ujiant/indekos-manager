import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useLocation, useNavigate } from "react-router-dom";
import { z } from "zod";
import { Kartu } from "@/components/ui/Kartu";
import { KolomIsian } from "@/components/ui/KolomIsian";
import { Lencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { useToast } from "@/components/ui/Toast";
import { useAuth } from "./authContext";

const skemaMasuk = z.object({
  email: z.string().trim().email("Masukkan alamat email yang valid, mis. nama@contoh.id."),
  kataSandi: z.string().min(8, "Kata sandi minimal 8 karakter."),
});

type FormMasuk = z.infer<typeof skemaMasuk>;

export function HalamanMasuk() {
  const { masukPratinjau } = useAuth();
  const { tampilkan } = useToast();
  const navigate = useNavigate();
  const location = useLocation();
  const namaMerek = import.meta.env.VITE_APP_BRAND_NAME || "Indekos";
  const logoUrl = import.meta.env.VITE_APP_LOGO_URL || "/brand/logo-mark.png";

  const tujuan =
    typeof location.state === "object" &&
    location.state !== null &&
    "dari" in location.state &&
    typeof (location.state as { dari?: unknown }).dari === "string"
      ? (location.state as { dari: string }).dari
      : "/";

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<FormMasuk>({
    resolver: zodResolver(skemaMasuk),
    defaultValues: { email: "", kataSandi: "" },
  });

  const onSubmit = (data: FormMasuk) => {
    const namaDepan = data.email.split("@")[0] || "Pengelola";
    masukPratinjau(namaDepan);
    tampilkan("Masuk ke mode pratinjau kerangka W0.", "sukses");
    navigate(tujuan, { replace: true });
  };

  return (
    <main
      id="konten-utama"
      className="flex min-h-dvh flex-col items-center justify-center bg-[var(--color-latar)] px-4 py-8"
    >
      <div className="w-full max-w-md space-y-5">
        <div className="text-center">
          <div className="mb-3 flex justify-center">
            <span className="inline-flex h-14 w-14 items-center justify-center rounded-2xl border border-[var(--color-garis)] bg-white p-2 shadow-xs">
              <img
                src={logoUrl}
                alt=""
                width={40}
                height={40}
                decoding="async"
                className="h-10 w-10 object-contain"
              />
            </span>
          </div>
          <div className="mb-2 flex justify-center">
            <Lencana varian="emas">Kerangka W0</Lencana>
          </div>
          <h1 className="text-2xl font-semibold tracking-tight text-[var(--color-teks)]">
            {namaMerek}
          </h1>
          <p className="mt-1 text-sm text-[var(--color-teks-sekunder)]">
            Masuk untuk mengelola properti, kamar, kontrak, dan tagihan kos.
          </p>
        </div>

        <Kartu>
          <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-4">
            <KolomIsian
              label="Alamat email"
              type="email"
              autoComplete="email"
              placeholder="nama@contoh.id"
              petunjuk="Gunakan email terdaftar Anda."
              required
              galat={errors.email?.message}
              {...register("email")}
            />

            <KolomIsian
              label="Kata sandi"
              type="password"
              autoComplete="current-password"
              placeholder="Minimal 8 karakter"
              required
              galat={errors.kataSandi?.message}
              {...register("kataSandi")}
            />

            <div className="space-y-2.5 pt-1">
              <Tombol type="submit" penuh memuat={isSubmitting}>
                Masuk
              </Tombol>
              <Tombol
                type="button"
                varian="sekunder"
                penuh
                onClick={() => {
                  masukPratinjau("Pengelola Pratinjau");
                  navigate(tujuan, { replace: true });
                }}
              >
                Masuk Mode Pratinjau (Dev W0)
              </Tombol>
            </div>
          </form>
        </Kartu>

        <p className="text-center text-xs text-[var(--color-teks-sekunder)]">
          Autentikasi penuh (verifikasi email &amp; 2FA TOTP) ditambahkan pada fase B1/W1.
        </p>
      </div>
    </main>
  );
}
