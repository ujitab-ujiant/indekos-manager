import { useId, useRef, useState, type ChangeEvent } from "react";
import { Lencana } from "@/components/ui/Lencana";
import { Tombol } from "@/components/ui/Tombol";
import { useToast } from "@/components/ui/Toast";
import { useAuth } from "@/features/auth/authContext";
import { unggahMultipart, unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import type { components } from "@/lib/api/schema";
import { kompresGambarSebelumUnggah } from "./kompresGambar";

export type JenisDokumenOnboarding = "pas_foto" | "ktp" | "foto_depan" | "bukti_kepemilikan";
export type DokumenPengajuanItem = components["schemas"]["DokumenPengajuanItem"];

const MAKS_UKURAN_BYTES = 5 * 1024 * 1024;
const MIME_DIIZINKAN = new Set(["image/jpeg", "image/png", "application/pdf"]);

function formatUkuran(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

export interface UnggahDokumenFieldProps {
  jenis: JenisDokumenOnboarding;
  judul: string;
  deskripsi: string;
  dokumenSaatIni: DokumenPengajuanItem[];
  banyak?: boolean;
  maksBanyak?: number;
  wajib?: boolean;
  disabled?: boolean;
  onDiperbarui: () => Promise<void> | void;
}

export function UnggahDokumenField({
  jenis,
  judul,
  deskripsi,
  dokumenSaatIni,
  banyak = false,
  maksBanyak = 5,
  wajib = true,
  disabled = false,
  onDiperbarui,
}: UnggahDokumenFieldProps) {
  const { api, ambilAccessToken, refreshAccessToken } = useAuth();
  const { tampilkan } = useToast();

  const fieldId = useId();
  const inputGaleriRef = useRef<HTMLInputElement>(null);
  const inputKameraRef = useRef<HTMLInputElement>(null);

  const [sedangUnggah, setSedangUnggah] = useState(false);
  const [persenUnggah, setPersenUnggah] = useState(0);
  const [statusTeks, setStatusTeks] = useState<string | null>(null);
  const [galat, setGalat] = useState<string | null>(null);
  const [menghapusId, setMenghapusId] = useState<string | null>(null);

  const batasTercapai = banyak && dokumenSaatIni.length >= maksBanyak;

  const prosesFile = async (fileAsli: File) => {
    setGalat(null);

    const tipeLower = fileAsli.type.toLowerCase();
    if (tipeLower && !MIME_DIIZINKAN.has(tipeLower)) {
      setGalat("Format berkas harus JPEG, PNG, atau PDF.");
      return;
    }

    setSedangUnggah(true);
    setPersenUnggah(5);
    setStatusTeks(tipeLower.startsWith("image/") ? "Mengompres gambar..." : "Menyiapkan berkas...");

    try {
      const fileSiap = await kompresGambarSebelumUnggah(fileAsli);
      if (fileSiap.size > MAKS_UKURAN_BYTES) {
        setGalat("Ukuran berkas setelah kompresi masih melebihi 5 MB.");
        setStatusTeks(null);
        return;
      }

      setStatusTeks("Mengunggah berkas...");
      const formData = new FormData();
      formData.append("jenis", jenis);
      formData.append("berkas", fileSiap, fileSiap.name);

      await unggahMultipart<DokumenPengajuanItem>({
        path: "/api/v1/onboarding/owner/dokumen",
        formData,
        getAccessToken: ambilAccessToken,
        refreshAccessToken,
        onProgress: (p) => setPersenUnggah(Math.max(10, p)),
      });

      // Untuk dokumen tunggal (pas_foto, ktp, foto_depan), hapus entri lama setelah yang baru berhasil.
      if (!banyak && dokumenSaatIni.length > 0) {
        for (const lama of dokumenSaatIni) {
          try {
            await api
              .DELETE("/api/v1/onboarding/owner/dokumen/{dokumen_id}", {
                params: { path: { dokumen_id: lama.id } },
              })
              .then(unwrapApi);
          } catch {
            // Abaikan bila penghapusan entri lama gagal; tetap muat ulang data terbaru.
          }
        }
      }

      setPersenUnggah(100);
      setStatusTeks("Berkas berhasil diunggah.");
      await onDiperbarui();
      tampilkan(`${judul} berhasil diunggah.`, "sukses");
    } catch (err) {
      setGalat(pesanGalatAman(err));
      setStatusTeks(null);
    } finally {
      setSedangUnggah(false);
    }
  };

  const handleInputChange = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    event.target.value = "";
    if (!file) return;
    void prosesFile(file);
  };

  const handleHapus = async (dokumenId: string) => {
    setGalat(null);
    setMenghapusId(dokumenId);
    try {
      await api
        .DELETE("/api/v1/onboarding/owner/dokumen/{dokumen_id}", {
          params: { path: { dokumen_id: dokumenId } },
        })
        .then(unwrapApi);
      await onDiperbarui();
      tampilkan("Dokumen dihapus.", "info");
    } catch (err) {
      setGalat(pesanGalatAman(err));
    } finally {
      setMenghapusId(null);
    }
  };

  return (
    <div className="space-y-3 rounded-xl border border-[var(--color-garis)] bg-[var(--color-permukaan)] p-4">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div className="min-w-0">
          <h3 className="text-sm font-semibold text-[var(--color-teks)]">
            {judul}
            {wajib ? (
              <span aria-hidden="true" className="ml-1 text-[var(--color-bahaya)]">
                *
              </span>
            ) : null}
          </h3>
          <p className="mt-0.5 text-xs text-[var(--color-teks-sekunder)]">{deskripsi}</p>
        </div>
        <Lencana varian={dokumenSaatIni.length > 0 ? "sukses" : "netral"}>
          {banyak
            ? `${dokumenSaatIni.length}/${maksBanyak} berkas`
            : dokumenSaatIni.length > 0
              ? "Sudah diunggah"
              : "Belum ada"}
        </Lencana>
      </div>

      {/* Input tersembunyi untuk galeri/berkas dan kamera HP */}
      <input
        ref={inputGaleriRef}
        id={`${fieldId}-galeri`}
        type="file"
        accept="image/jpeg,image/png,application/pdf"
        onChange={handleInputChange}
        className="visually-hidden"
        tabIndex={-1}
      />
      <input
        ref={inputKameraRef}
        id={`${fieldId}-kamera`}
        type="file"
        accept="image/*"
        capture="environment"
        onChange={handleInputChange}
        className="visually-hidden"
        tabIndex={-1}
      />

      {dokumenSaatIni.length > 0 ? (
        <ul className="space-y-2">
          {dokumenSaatIni.map((doc, idx) => {
            const adalahGambar = doc.mime.startsWith("image/");
            return (
              <li
                key={doc.id}
                className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-[var(--color-garis)] bg-[var(--color-latar)] p-2.5"
              >
                <div className="flex min-w-0 items-center gap-3">
                  {adalahGambar && doc.url_bertanda_tangan ? (
                    <img
                      src={doc.url_bertanda_tangan}
                      alt={`Pratinjau ${judul} #${idx + 1}`}
                      width={56}
                      height={56}
                      className="h-14 w-14 shrink-0 rounded-md border border-[var(--color-garis)] object-cover"
                    />
                  ) : (
                    <span className="inline-flex h-14 w-14 shrink-0 items-center justify-center rounded-md border border-[var(--color-garis)] bg-white text-xs font-semibold text-[var(--color-marun)]">
                      {doc.mime === "application/pdf" ? "PDF" : "BERKAS"}
                    </span>
                  )}
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium text-[var(--color-teks)]">
                      {judul} {banyak ? `#${idx + 1}` : ""}
                    </p>
                    <p className="text-xs tabular-nums text-[var(--color-teks-sekunder)]">
                      {doc.mime} &middot; {formatUkuran(doc.ukuran)}
                    </p>
                  </div>
                </div>

                <Tombol
                  varian="sekunder"
                  disabled={disabled || sedangUnggah}
                  memuat={menghapusId === doc.id}
                  onClick={() => void handleHapus(doc.id)}
                >
                  Hapus
                </Tombol>
              </li>
            );
          })}
        </ul>
      ) : null}

      {sedangUnggah ? (
        <div className="space-y-1.5">
          <progress
            className="indekos-progress"
            value={persenUnggah}
            max={100}
            aria-label={`Kemajuan unggah ${judul}`}
          />
          <p role="status" className="text-xs text-[var(--color-teks-sekunder)]">
            {statusTeks ?? "Mengunggah..."} ({persenUnggah}%)
          </p>
        </div>
      ) : statusTeks && !galat ? (
        <p role="status" className="text-xs font-medium text-[var(--color-sukses)]">
          {statusTeks}
        </p>
      ) : null}

      {galat ? (
        <p role="alert" className="text-xs font-medium text-[var(--color-bahaya)]">
          {galat}
        </p>
      ) : null}

      {!batasTercapai ? (
        <div className="flex flex-wrap gap-2">
          <Tombol
            varian="sekunder"
            disabled={disabled || sedangUnggah}
            onClick={() => inputGaleriRef.current?.click()}
          >
            {!banyak && dokumenSaatIni.length > 0 ? "Ganti Berkas" : "Pilih Berkas / Galeri"}
          </Tombol>
          <Tombol
            varian="sekunder"
            disabled={disabled || sedangUnggah}
            onClick={() => inputKameraRef.current?.click()}
          >
            Ambil Foto (Kamera)
          </Tombol>
        </div>
      ) : null}
    </div>
  );
}
