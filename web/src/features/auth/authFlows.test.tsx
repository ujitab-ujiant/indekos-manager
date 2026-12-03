import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import QRCode from "qrcode";
import type { ReactNode } from "react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { AuthProvider, type DataSesi } from "@/features/auth/authContext";
import { HalamanDaftar } from "@/features/auth/HalamanDaftar";
import { HalamanLupaPassword } from "@/features/auth/HalamanLupaPassword";
import { HalamanMasuk } from "@/features/auth/HalamanMasuk";
import { HalamanResetPassword } from "@/features/auth/HalamanResetPassword";
import { HalamanUndangan } from "@/features/auth/HalamanUndangan";
import { HalamanVerifikasiEmail } from "@/features/auth/HalamanVerifikasiEmail";
import { BagianKeamanan2FA } from "@/features/profil/BagianKeamanan2FA";
import { BagianPerangkatSesi } from "@/features/profil/BagianPerangkatSesi";
import { HalamanAwal } from "@/features/publik/HalamanAwal";

function buatJsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function Pembungkus({
  children,
  ruteAwal = ["/"],
  sesiAwal = null,
}: {
  children: ReactNode;
  ruteAwal?: string[];
  sesiAwal?: DataSesi | null;
}) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return (
    <QueryClientProvider client={qc}>
      <MemoryRouter initialEntries={ruteAwal}>
        <ToastProvider>
          <AuthProvider sesiAwal={sesiAwal}>{children}</AuthProvider>
        </ToastProvider>
      </MemoryRouter>
    </QueryClientProvider>
  );
}

const SESI_PENGGUNA: DataSesi = {
  pengguna: {
    id: "akun-1",
    nama: "Nadia Uji",
    email: "nadia@example.invalid",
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

describe("alur halaman awal, autentikasi, 2FA QR, dan perangkat aktif W1", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  it("merender HalamanAwal dengan konfigurasi platform dinamis dari API", async () => {
    vi.spyOn(globalThis, "fetch").mockImplementation(async (input) => {
      const url = input instanceof Request ? input.url : String(input);
      if (url.includes("/api/v1/platform/config")) {
        return buatJsonResponse({
          branding: {
            nama: "KosMandiri",
            slogan: "Slogan Uji Dinamis",
            logo_url: "/brand/logo-mark.png",
          },
          halaman_awal: {
            judul: "Temukan Kos Nyaman Uji",
            subjudul: "Cari kos terdekat dan pantau hunian dari satu akun.",
            judul_pemilik: "Punya Kos Sendiri Uji?",
            subjudul_pemilik: "Beralih ke mode Pemilik kapan saja.",
            daftar_keunggulan: ["Poin satu otomatis", "Poin dua cepat"],
            tampil_tombol_daftar_pemilik: true,
            tampil_tombol_aktivasi_penghuni: true,
          },
        });
      }
      return buatJsonResponse({}, 404);
    });

    render(
      <Pembungkus>
        <HalamanAwal />
      </Pembungkus>,
    );

    expect(
      await screen.findByRole("heading", { name: "Temukan Kos Nyaman Uji" }),
    ).toBeInTheDocument();
    expect(document.title).toBe("KosMandiri — Slogan Uji Dinamis");
    expect(screen.getByRole("link", { name: "Daftar Gratis" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Punya Kos Sendiri Uji?" })).toBeInTheDocument();
    expect(screen.getAllByText("KosMandiri").length).toBeGreaterThan(0);
    expect(screen.getByText("Poin satu otomatis")).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "Daftar sebagai Pemilik Kos" })).toBeInTheDocument();
  });

  it("melakukan pendaftaran dengan autocomplete new-password dan menampilkan pesan non-enumeratif", async () => {
    const user = userEvent.setup();
    vi.spyOn(globalThis, "fetch").mockImplementation(async (input) => {
      const url = input instanceof Request ? input.url : String(input);
      if (url.includes("/api/v1/platform/config")) {
        return buatJsonResponse({}, 404);
      }
      if (url.includes("/api/v1/auth/daftar")) {
        return buatJsonResponse({ pesan: "Jika email sah, tautan verifikasi telah dikirim." }, 202);
      }
      return buatJsonResponse({}, 404);
    });

    render(
      <Pembungkus ruteAwal={["/daftar"]}>
        <HalamanDaftar />
      </Pembungkus>,
    );

    const inputNama = screen.getByLabelText(/Nama lengkap/i);
    const inputEmail = screen.getByLabelText(/Alamat email/i);
    const inputSandi = screen.getByLabelText(/^Kata sandi/i);

    expect(inputEmail).toHaveAttribute("autocomplete", "username");
    expect(inputEmail).toHaveAttribute("spellcheck", "false");
    expect(inputSandi).toHaveAttribute("autocomplete", "new-password");

    await user.type(inputNama, "Nadia Uji");
    await user.type(inputEmail, "nadia@example.invalid");
    await user.type(inputSandi, "rahasia1234");
    await user.click(screen.getByRole("button", { name: "Daftar Akun" }));

    expect(
      await screen.findByText("Jika email sah, tautan verifikasi telah dikirim."),
    ).toBeInTheDocument();
  });

  it("memverifikasi token email otomatis dari query URL", async () => {
    const fetchSpy = vi.spyOn(globalThis, "fetch").mockImplementation(async (input) => {
      const url = input instanceof Request ? input.url : String(input);
      if (url.includes("/api/v1/auth/verifikasi-email")) {
        return buatJsonResponse({ pesan: "Email berhasil diverifikasi." }, 200);
      }
      return buatJsonResponse({}, 404);
    });

    render(
      <Pembungkus ruteAwal={["/verifikasi-email?token=tok-verif-123"]}>
        <HalamanVerifikasiEmail />
      </Pembungkus>,
    );

    expect(await screen.findByText("Email berhasil diverifikasi.")).toBeInTheDocument();
    expect(
      fetchSpy.mock.calls.filter(([u]) =>
        String(u instanceof Request ? u.url : u).includes("/verifikasi-email"),
      ),
    ).toHaveLength(1);
  });

  it("menjalankan alur masuk dengan tantangan 2FA single input dan toggle kode cadangan", async () => {
    const user = userEvent.setup();
    vi.spyOn(globalThis, "fetch").mockImplementation(async (input) => {
      const url = input instanceof Request ? input.url : String(input);
      if (url.includes("/api/v1/auth/masuk/2fa")) {
        return buatJsonResponse({
          access_token: "token-memori-2fa",
          kedaluwarsa_at: "2026-12-03T12:00:00Z",
          akun: {
            id: "akun-1",
            nama: "Nadia Uji",
            email: "nadia@example.invalid",
            email_terverifikasi: true,
            totp_aktif: true,
          },
        });
      }
      if (url.includes("/api/v1/auth/masuk")) {
        return buatJsonResponse({
          membutuhkan_2fa: true,
          tantangan_token: "tantangan-abc",
        });
      }
      if (url.includes("/api/v1/me")) {
        return buatJsonResponse({
          akun: {
            id: "akun-1",
            nama: "Nadia Uji",
            email: "nadia@example.invalid",
            email_terverifikasi: true,
            totp_aktif: true,
          },
          keanggotaan: [],
        });
      }
      return buatJsonResponse({}, 404);
    });

    render(
      <Pembungkus ruteAwal={["/masuk"]}>
        <Routes>
          <Route path="/masuk" element={<HalamanMasuk />} />
          <Route path="/" element={<p>Beranda Tujuan</p>} />
        </Routes>
      </Pembungkus>,
    );

    await user.type(screen.getByLabelText(/Email atau nomor HP/i), "nadia@example.invalid");
    await user.type(screen.getByLabelText(/^Kata sandi/i), "sandiaman123");
    await user.click(screen.getByRole("button", { name: "Masuk" }));

    const inputKode = await screen.findByLabelText(/Kode autentikator 6 digit/i);
    expect(inputKode).toHaveAttribute("type", "text");
    expect(inputKode).toHaveAttribute("inputmode", "numeric");
    expect(inputKode).toHaveAttribute("autocomplete", "one-time-code");

    await user.click(screen.getByRole("button", { name: "Gunakan kode cadangan" }));
    const inputCadangan = screen.getByLabelText(/Kode cadangan/i);
    expect(inputCadangan).toHaveAttribute("inputmode", "text");

    await user.type(inputCadangan, "ABCD-EFGH");
    await user.click(screen.getByRole("button", { name: /Verifikasi & Masuk/i }));

    expect(await screen.findByText("Beranda Tujuan")).toBeInTheDocument();
  });

  it("mendukung lupa kata sandi, reset kata sandi, dan penerimaan undangan", async () => {
    const user = userEvent.setup();
    vi.spyOn(globalThis, "fetch").mockImplementation(async (input) => {
      const url = input instanceof Request ? input.url : String(input);
      if (url.includes("/api/v1/auth/lupa-password")) {
        return buatJsonResponse({ pesan: "Tautan reset dikirim jika email terdaftar." }, 202);
      }
      if (url.includes("/api/v1/auth/reset-password")) {
        return buatJsonResponse({ pesan: "Kata sandi berhasil diperbarui." }, 200);
      }
      if (url.includes("/api/v1/undangan/cek")) {
        return buatJsonResponse({
          workspace_nama: "Kos Melati Uji",
          jenis: "staf",
          tujuan_nama: "Raka Uji",
          peran_label: "Penjaga Cabang",
          sah: true,
          status: "menunggu",
        });
      }
      if (url.includes("/api/v1/undangan/terima")) {
        return buatJsonResponse({ pesan: "Undangan berhasil diterima." });
      }
      return buatJsonResponse({}, 404);
    });

    const { unmount } = render(
      <Pembungkus ruteAwal={["/lupa-password"]}>
        <HalamanLupaPassword />
      </Pembungkus>,
    );
    await user.type(screen.getByLabelText(/Alamat email/i), "nadia@example.invalid");
    await user.click(screen.getByRole("button", { name: "Kirim Tautan Atur Ulang" }));
    expect(
      await screen.findByText("Tautan reset dikirim jika email terdaftar."),
    ).toBeInTheDocument();
    unmount();

    const resetView = render(
      <Pembungkus ruteAwal={["/reset-password?token=tok-reset-1"]}>
        <HalamanResetPassword />
      </Pembungkus>,
    );
    await user.type(screen.getByLabelText(/Kata sandi baru/i), "sandibaruuji99");
    await user.click(screen.getByRole("button", { name: "Simpan Kata Sandi Baru" }));
    expect(await screen.findByText("Kata sandi berhasil diperbarui.")).toBeInTheDocument();
    resetView.unmount();

    render(
      <Pembungkus ruteAwal={["/undangan?token=tok-undangan-1"]}>
        <HalamanUndangan />
      </Pembungkus>,
    );
    expect(await screen.findByText("Kos Melati Uji")).toBeInTheDocument();
    await user.type(screen.getByLabelText(/Kata sandi baru/i), "sandistafuji1");
    await user.click(screen.getByRole("button", { name: "Terima Undangan" }));
    expect(await screen.findByText("Undangan berhasil diterima.")).toBeInTheDocument();
  });

  it("menampilkan QR Code 2FA, mengonfirmasi OTP, dan mencabut sesi perangkat lain", async () => {
    const user = userEvent.setup();
    vi.spyOn(QRCode, "toDataURL").mockResolvedValue("data:image/png;base64,AAAA" as never);

    const daftarSesi = [
      {
        id: "sesi-kini",
        kanal: "web",
        user_agent: "Mozilla/5.0 Edg/158.0",
        ip: "127.0.0.1",
        dibuat_at: "2026-12-03T01:00:00Z",
        terakhir_dipakai_at: "2026-12-03T02:00:00Z",
        kedaluwarsa_at: "2026-12-10T01:00:00Z",
        sesi_saat_ini: true,
      },
      {
        id: "sesi-lain",
        kanal: "mobile",
        user_agent: "Android App Uji",
        ip: "192.0.2.10",
        dibuat_at: "2026-12-02T01:00:00Z",
        kedaluwarsa_at: "2026-12-10T01:00:00Z",
        sesi_saat_ini: false,
      },
    ];

    let dicabut = false;
    vi.spyOn(globalThis, "fetch").mockImplementation(async (input, init) => {
      const url = input instanceof Request ? input.url : String(input);
      const method = (input instanceof Request ? input.method : init?.method) ?? "GET";

      if (url.includes("/api/v1/me/2fa/daftar")) {
        return buatJsonResponse({
          secret: "JBSWY3DPEHPK3PXP",
          url_otpauth: "otpauth://totp/Indekos:nadia@example.invalid?secret=JBSWY3DPEHPK3PXP",
        });
      }
      if (url.includes("/api/v1/me/2fa/konfirmasi")) {
        return buatJsonResponse({
          kode_cadangan: [
            "1111-AAAA",
            "2222-BBBB",
            "3333-CCCC",
            "4444-DDDD",
            "5555-EEEE",
            "6666-FFFF",
            "7777-GGGG",
            "8888-HHHH",
          ],
        });
      }
      if (url.includes("/api/v1/me/sesi/sesi-lain") && method === "DELETE") {
        dicabut = true;
        return buatJsonResponse({ pesan: "Sesi dicabut" });
      }
      if (url.endsWith("/api/v1/me/sesi")) {
        return buatJsonResponse({
          items: dicabut ? daftarSesi.slice(0, 1) : daftarSesi,
        });
      }
      if (url.endsWith("/api/v1/me")) {
        return buatJsonResponse({
          akun: {
            id: "akun-1",
            nama: "Nadia Uji",
            email: "nadia@example.invalid",
            email_terverifikasi: true,
            totp_aktif: true,
          },
          keanggotaan: [],
        });
      }
      return buatJsonResponse({}, 404);
    });

    render(
      <Pembungkus sesiAwal={SESI_PENGGUNA}>
        <div>
          <BagianKeamanan2FA />
          <BagianPerangkatSesi />
        </div>
      </Pembungkus>,
    );

    await user.click(screen.getByRole("button", { name: "Aktifkan 2FA" }));
    const qrImg = await screen.findByAltText("Kode QR aplikasi autentikator 2FA");
    expect(qrImg).toHaveAttribute("src", "data:image/png;base64,AAAA");
    expect(screen.getByText("JBSWY3DPEHPK3PXP")).toBeInTheDocument();

    await user.type(screen.getByLabelText(/Masukkan kode 6 digit/i), "123456");
    await user.click(screen.getByRole("button", { name: /Verifikasi & Aktifkan 2FA/i }));

    expect(await screen.findByText("Simpan 8 Kode Cadangan Ini")).toBeInTheDocument();
    expect(screen.getByText("1111-AAAA")).toBeInTheDocument();
    expect(screen.getByText("8888-HHHH")).toBeInTheDocument();

    // Pastikan sesi lain tampil lalu cabut
    expect(await screen.findByText("Android App Uji")).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Cabut" }));

    await waitFor(() => {
      expect(screen.queryByText("Android App Uji")).not.toBeInTheDocument();
    });
  });
});
