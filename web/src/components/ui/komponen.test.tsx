import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Dialog } from "./Dialog";
import { GalatBatas } from "./GalatBatas";
import { KolomIsian } from "./KolomIsian";
import { TabelKartu } from "./TabelKartu";
import { TampilanKosong } from "./TampilanKosong";
import { ToastProvider, useToast } from "./Toast";
import { Tombol } from "./Tombol";

describe("komponen UI dasar W0", () => {
  it("Tombol mencegah klik ganda saat status memuat", async () => {
    const user = userEvent.setup();
    const onClick = vi.fn();
    render(
      <Tombol memuat onClick={onClick}>
        Simpan
      </Tombol>,
    );
    const btn = screen.getByRole("button", { name: /Memproses/i });
    expect(btn).toBeDisabled();
    await user.click(btn);
    expect(onClick).not.toHaveBeenCalled();
  });

  it("KolomIsian menautkan label dan menampilkan galat aksesibel", () => {
    render(
      <KolomIsian
        label="Nomor WhatsApp"
        petunjuk="Awali dengan 08 atau 62"
        galat="Nomor wajib diisi"
      />,
    );
    const input = screen.getByLabelText("Nomor WhatsApp");
    expect(input).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByRole("alert")).toHaveTextContent("Nomor wajib diisi");
  });

  it("Dialog membuka <dialog> dan memanggil onTutup saat tombol tutup diklik", async () => {
    const user = userEvent.setup();
    const onTutup = vi.fn();
    render(
      <Dialog terbuka onTutup={onTutup} judul="Konfirmasi">
        <p>Isi dialog uji</p>
      </Dialog>,
    );
    expect(screen.getByRole("heading", { name: "Konfirmasi" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Tutup dialog" }));
    expect(onTutup).toHaveBeenCalledTimes(1);
  });

  it("TabelKartu merender header semantik dan TampilanKosong saat data kosong", () => {
    const { rerender } = render(
      <TabelKartu
        keterangan="Daftar uji"
        data={[{ id: "1", nama: "Kamar 101", harga: "Rp 1.500.000" }]}
        ambilKunci={(d) => d.id}
        kolomUtama={{ kunci: "nama", judul: "Kamar", render: (d) => d.nama }}
        kolomLain={[{ kunci: "harga", judul: "Harga", angka: true, render: (d) => d.harga }]}
      />,
    );
    expect(screen.getByRole("region", { name: "Daftar uji" })).toBeInTheDocument();
    expect(screen.getByRole("rowheader", { name: "Kamar 101" })).toBeInTheDocument();

    rerender(
      <TabelKartu
        keterangan="Daftar uji"
        data={[]}
        ambilKunci={(d: { id: string }) => d.id}
        kolomUtama={{ kunci: "nama", judul: "Kamar", render: () => null }}
        kolomLain={[]}
        kosong={<TampilanKosong judul="Belum ada data" keterangan="Tambahkan kamar pertama." />}
      />,
    );
    expect(screen.getByText("Belum ada data")).toBeInTheDocument();
  });

  it("Toast menampilkan notifikasi di region dan dapat ditutup", async () => {
    const user = userEvent.setup();
    function Pemicu() {
      const { tampilkan } = useToast();
      return <Tombol onClick={() => tampilkan("Tersimpan", "sukses")}>Kirim</Tombol>;
    }
    render(
      <ToastProvider>
        <Pemicu />
      </ToastProvider>,
    );
    await user.click(screen.getByRole("button", { name: "Kirim" }));
    expect(screen.getByRole("region", { name: "Notifikasi" })).toHaveTextContent("Tersimpan");
    await user.click(screen.getByRole("button", { name: "Tutup notifikasi" }));
    expect(screen.getByRole("region", { name: "Notifikasi" })).not.toHaveTextContent("Tersimpan");
  });

  it("GalatBatas menangkap error render anak", () => {
    const spy = vi.spyOn(console, "error").mockImplementation(() => {});
    function Rusak(): never {
      throw new Error("simulasi rusak");
    }
    render(
      <GalatBatas>
        <Rusak />
      </GalatBatas>,
    );
    expect(screen.getByRole("alert")).toHaveTextContent("Terjadi kendala tampilan");
    spy.mockRestore();
  });
});
