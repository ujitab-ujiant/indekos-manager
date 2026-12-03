import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { describe, expect, it } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { useIzin } from "@/lib/izin";
import { AuthProvider, type DataSesi } from "./authContext";
import { HalamanMasuk } from "./HalamanMasuk";
import { RuteTerlindungi } from "./RuteTerlindungi";

function HalamanIzinUji() {
  const { can } = useIzin();
  return (
    <div>
      <p>Halaman Terlindungi</p>
      <p>{can("kontrak.activate") ? "Bisa Aktifkan" : "Tidak Bisa"}</p>
    </div>
  );
}

describe("RuteTerlindungi, izin, dan penyimpanan token memori", () => {
  it("mengalihkan pengguna belum login ke /masuk", () => {
    localStorage.clear();
    render(
      <MemoryRouter initialEntries={["/"]}>
        <AuthProvider>
          <Routes>
            <Route path="/masuk" element={<p>Layar Masuk</p>} />
            <Route
              path="/"
              element={
                <RuteTerlindungi>
                  <HalamanIzinUji />
                </RuteTerlindungi>
              }
            />
          </Routes>
        </AuthProvider>
      </MemoryRouter>,
    );
    expect(screen.getByText("Layar Masuk")).toBeInTheDocument();
    expect(localStorage.length).toBe(0);
  });

  it("mengizinkan akses saat sesi aktif, membaca izin dari konteks, dan tidak menyentuh localStorage", () => {
    localStorage.clear();
    const sesi: DataSesi = {
      pengguna: { id: "u1", nama: "Uji", email: "uji@example.invalid" },
      daftarMode: [
        {
          id: "m1",
          tipe: "pemilik",
          label: "Pemilik",
          sublabel: "Semua properti",
          izin: ["kontrak.activate"],
        },
      ],
      modeAktifId: "m1",
    };

    render(
      <MemoryRouter initialEntries={["/"]}>
        <AuthProvider sesiAwal={sesi}>
          <Routes>
            <Route
              path="/"
              element={
                <RuteTerlindungi>
                  <HalamanIzinUji />
                </RuteTerlindungi>
              }
            />
          </Routes>
        </AuthProvider>
      </MemoryRouter>,
    );

    expect(screen.getByText("Halaman Terlindungi")).toBeInTheDocument();
    expect(screen.getByText("Bisa Aktifkan")).toBeInTheDocument();
    expect(localStorage.length).toBe(0);
  });

  it("menampilkan logo terkonfigurasi dan merek default pada HalamanMasuk", () => {
    localStorage.clear();
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const { container } = render(
      <QueryClientProvider client={qc}>
        <MemoryRouter initialEntries={["/masuk"]}>
          <ToastProvider>
            <AuthProvider>
              <HalamanMasuk />
            </AuthProvider>
          </ToastProvider>
        </MemoryRouter>
      </QueryClientProvider>,
    );

    const img = container.querySelector("img");
    const namaMerekHarapan = import.meta.env.VITE_APP_BRAND_NAME || "Indekos";
    expect(img).not.toBeNull();
    expect(img).toHaveAttribute("src", "/brand/logo-mark.png");
    expect(screen.getByRole("link", { name: namaMerekHarapan })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Masuk ke Akun" })).toBeInTheDocument();
    expect(localStorage.length).toBe(0);
  });
});
