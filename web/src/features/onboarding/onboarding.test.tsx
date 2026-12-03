import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReactNode } from "react";
import { MemoryRouter } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { AuthProvider, type DataSesi } from "@/features/auth/authContext";
import * as apiClient from "@/lib/api/client";
import type { components } from "@/lib/api/schema";
import { HalamanDaftarPemilik } from "./HalamanDaftarPemilik";
import { kompresGambarSebelumUnggah } from "./kompresGambar";

type PengajuanOwnerResponse = components["schemas"]["PengajuanOwnerResponse"];

function buatJsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function Pembungkus({ children, sesi = SESI_UJI }: { children: ReactNode; sesi?: DataSesi }) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return (
    <QueryClientProvider client={qc}>
      <MemoryRouter>
        <ToastProvider>
          <AuthProvider sesiAwal={sesi}>{children}</AuthProvider>
        </ToastProvider>
      </MemoryRouter>
    </QueryClientProvider>
  );
}

const SESI_UJI: DataSesi = {
  pengguna: {
    id: "akun-owner-uji",
    nama: "Budi Uji",
    email: "budi@example.invalid",
    emailTerverifikasi: true,
    totpAktif: false,
  },
  keanggotaan: [],
  daftarMode: [
    {
      id: "mode-pengguna",
      tipe: "pengguna",
      label: "Pengguna",
      sublabel: "Jelajah & Kost Saya",
      izin: [],
    },
  ],
  modeAktifId: "mode-pengguna",
};

describe("wizard onboarding pemilik kos W1", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("melewati berkas PDF tanpa mengubah isi saat kompresGambarSebelumUnggah dipanggil", async () => {
    const pdf = new File([new Uint8Array([37, 80, 68, 70])], "shm-uji.pdf", {
      type: "application/pdf",
    });
    const hasil = await kompresGambarSebelumUnggah(pdf);
    expect(hasil).toBe(pdf);
  });

  it("menjalankan alur wizard 4 langkah dari 404 hingga kirim pengajuan menunggu_review", async () => {
    const user = userEvent.setup();
    let pengajuanState: PengajuanOwnerResponse | null = null;

    vi.spyOn(apiClient, "unggahMultipart").mockImplementation(async (opsi) => {
      const jenisRaw = opsi.formData.get("jenis");
      const jenis = (typeof jenisRaw === "string" ? jenisRaw : "ktp") as
        "pas_foto" | "ktp" | "foto_depan" | "bukti_kepemilikan";
      const doc = {
        id: `doc-${jenis}`,
        jenis,
        mime: "application/pdf",
        ukuran: 1024,
        dibuat_at: "2026-12-03T01:00:00Z",
      };
      if (pengajuanState) {
        pengajuanState = {
          ...pengajuanState,
          dokumen: [...pengajuanState.dokumen, doc],
        };
      }
      return doc;
    });

    vi.spyOn(globalThis, "fetch").mockImplementation(async (input, init) => {
      const url = input instanceof Request ? input.url : String(input);
      const method = (input instanceof Request ? input.method : init?.method) ?? "GET";

      if (url.endsWith("/api/v1/onboarding/owner") && method === "GET") {
        if (!pengajuanState) {
          return buatJsonResponse(
            { kode: "belum_ada_pengajuan", pesan: "Belum ada pengajuan" },
            404,
          );
        }
        return buatJsonResponse(pengajuanState, 200);
      }

      if (url.endsWith("/api/v1/onboarding/owner/draf") && method === "PUT") {
        pengajuanState = {
          id: "pengajuan-uji-1",
          status: "draf",
          nama_ktp: "Budi Uji",
          jenis_pemilik: "perorangan",
          alamat_domisili: "Jl. Contoh No. 12, Jakarta",
          nomor_wa: "081200000001",
          ktp_terisi: true,
          nama_properti: "Kos Mawar Uji",
          alamat_properti: "Jl. Mawar No. 9, Jakarta",
          perkiraan_kamar: 14,
          kontak_properti: "",
          dokumen: pengajuanState?.dokumen ?? [],
        };
        return buatJsonResponse(pengajuanState, 200);
      }

      if (url.endsWith("/api/v1/onboarding/owner/kirim") && method === "POST") {
        pengajuanState = {
          ...(pengajuanState as PengajuanOwnerResponse),
          status: "menunggu_review",
        };
        return buatJsonResponse(pengajuanState, 200);
      }

      return buatJsonResponse({}, 404);
    });

    const { container } = render(
      <Pembungkus>
        <HalamanDaftarPemilik />
      </Pembungkus>,
    );

    // Langkah 1
    await user.type(await screen.findByLabelText(/Nama lengkap sesuai KTP/i), "Budi Uji");
    await user.type(
      screen.getByLabelText(/Alamat domisili saat ini/i),
      "Jl. Contoh No. 12, Jakarta",
    );
    await user.type(screen.getByLabelText(/Nomor WhatsApp aktif/i), "081200000001");
    await user.type(screen.getByLabelText(/Nomor Induk Kependudukan/i), "3201000000000001");
    await user.click(screen.getByRole("button", { name: "Lanjut ke Data Properti" }));

    // Langkah 2
    await user.type(await screen.findByLabelText(/Nama properti kos/i), "Kos Mawar Uji");
    await user.type(screen.getByLabelText(/Alamat lengkap properti/i), "Jl. Mawar No. 9, Jakarta");
    const kamarInput = screen.getByLabelText(/Perkiraan jumlah kamar/i);
    await user.clear(kamarInput);
    await user.type(kamarInput, "14");
    await user.click(screen.getByRole("button", { name: /Simpan & Lanjut Unggah Dokumen/i }));

    // Langkah 3: unggah ke-4 dokumen wajib via input galeri
    expect(await screen.findByText(/Langkah 3: Unggah Dokumen Verifikasi/i)).toBeInTheDocument();
    const inputGaleriList = container.querySelectorAll('input[type="file"][accept*="pdf"]');
    expect(inputGaleriList).toHaveLength(4);

    for (const inputEl of Array.from(inputGaleriList)) {
      const berkas = new File([new Uint8Array([37, 80, 68, 70])], "dok.pdf", {
        type: "application/pdf",
      });
      await user.upload(inputEl as HTMLInputElement, berkas);
    }

    await user.click(screen.getByRole("button", { name: /Lanjut ke Tinjau & Kirim/i }));

    // Langkah 4: kirim pengajuan lewat dialog konfirmasi
    await user.click(await screen.findByRole("button", { name: "Kirim Pengajuan" }));
    await user.click(await screen.findByRole("button", { name: "Ya, Kirim Sekarang" }));

    expect(
      await screen.findByRole("heading", { name: "Status Pendaftaran Pemilik Kos" }),
    ).toBeInTheDocument();
    expect(screen.getByText("Menunggu Review")).toBeInTheDocument();
  });

  it("menampilkan catatan revisi pada status perlu_revisi dan alasan pada ditolak", async () => {
    vi.spyOn(globalThis, "fetch").mockResolvedValueOnce(
      buatJsonResponse({
        id: "pengajuan-rev",
        status: "perlu_revisi",
        nama_ktp: "Budi Uji",
        jenis_pemilik: "perorangan",
        alamat_domisili: "Jl. Contoh No. 12",
        nomor_wa: "081200000001",
        ktp_terisi: true,
        nama_properti: "Kos Mawar Uji",
        alamat_properti: "Jl. Mawar No. 9",
        perkiraan_kamar: 10,
        kontak_properti: "",
        alasan_keputusan: "Foto KTP kurang terbaca",
        item_revisi: ["Unggah ulang foto KTP"],
        dokumen: [],
      }),
    );

    const viewRev = render(
      <Pembungkus>
        <HalamanDaftarPemilik />
      </Pembungkus>,
    );
    expect(await screen.findByText("Unggah ulang foto KTP")).toBeInTheDocument();
    viewRev.unmount();

    vi.spyOn(globalThis, "fetch").mockResolvedValueOnce(
      buatJsonResponse({
        id: "pengajuan-tolak",
        status: "ditolak",
        nama_ktp: "Budi Uji",
        jenis_pemilik: "perorangan",
        alamat_domisili: "Jl. Contoh No. 12",
        nomor_wa: "081200000001",
        ktp_terisi: true,
        nama_properti: "Kos Mawar Uji",
        alamat_properti: "Jl. Mawar No. 9",
        perkiraan_kamar: 10,
        kontak_properti: "",
        alasan_keputusan: "Dokumen bukti kepemilikan tidak sah.",
        dokumen: [],
      }),
    );

    render(
      <Pembungkus>
        <HalamanDaftarPemilik />
      </Pembungkus>,
    );
    expect(await screen.findByText("Dokumen bukti kepemilikan tidak sah.")).toBeInTheDocument();
  });
});
