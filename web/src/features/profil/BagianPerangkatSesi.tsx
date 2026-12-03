import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { Dialog } from "@/components/ui/Dialog";
import { Kartu } from "@/components/ui/Kartu";
import { Lencana } from "@/components/ui/Lencana";
import { Memuat } from "@/components/ui/Memuat";
import { TabelKartu, type KolomTabel } from "@/components/ui/TabelKartu";
import { Tombol } from "@/components/ui/Tombol";
import { useToast } from "@/components/ui/Toast";
import { useAuth } from "@/features/auth/authContext";
import { unwrapApi } from "@/lib/api/client";
import { pesanGalatAman } from "@/lib/api/errors";
import type { components } from "@/lib/api/schema";

type SesiPerangkatItem = components["schemas"]["SesiPerangkatItem"];

function formatWaktuSesi(iso: string): string {
  const dt = new Date(iso);
  if (Number.isNaN(dt.getTime())) return "-";
  return new Intl.DateTimeFormat("id-ID", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(dt);
}

function ringkasUserAgent(ua: string): string {
  const teks = ua.trim();
  if (!teks) return "Peramban tidak dikenal";
  if (teks.includes("Edg/")) return `Microsoft Edge (${teks.slice(0, 48)})`;
  if (teks.includes("Chrome/")) return `Google Chrome (${teks.slice(0, 48)})`;
  if (teks.includes("Firefox/")) return `Mozilla Firefox (${teks.slice(0, 48)})`;
  if (teks.length > 56) return `${teks.slice(0, 56)}...`;
  return teks;
}

export function BagianPerangkatSesi() {
  const { api, keluar } = useAuth();
  const { tampilkan } = useToast();
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const [konfirmasiSemua, setKonfirmasiSemua] = useState(false);

  const querySesi = useQuery({
    queryKey: ["me", "sesi"],
    queryFn: () => api.GET("/api/v1/me/sesi").then(unwrapApi),
  });

  const mutasiCabut = useMutation({
    mutationFn: (sesiId: string) =>
      api
        .DELETE("/api/v1/me/sesi/{sesi_id}", {
          params: { path: { sesi_id: sesiId } },
        })
        .then(unwrapApi),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["me", "sesi"] });
      tampilkan("Sesi perangkat berhasil dicabut.", "sukses");
    },
    onError: (err) => {
      tampilkan(pesanGalatAman(err), "galat");
    },
  });

  const mutasiKeluarSemua = useMutation({
    mutationFn: () => api.DELETE("/api/v1/me/sesi").then(unwrapApi),
    onSuccess: async () => {
      setKonfirmasiSemua(false);
      tampilkan("Semua sesi perangkat telah diakhiri.", "sukses");
      await keluar();
      navigate("/masuk", { replace: true });
    },
    onError: (err) => {
      tampilkan(pesanGalatAman(err), "galat");
    },
  });

  const kolomLain: KolomTabel<SesiPerangkatItem>[] = [
    {
      kunci: "kanal",
      judul: "Kanal",
      render: (item) => <Lencana>{item.kanal.toUpperCase()}</Lencana>,
    },
    {
      kunci: "ip",
      judul: "Alamat IP",
      render: (item) => (
        <span className="tabular-nums text-[var(--color-teks-sekunder)]">{item.ip || "-"}</span>
      ),
    },
    {
      kunci: "aktivitas",
      judul: "Terakhir Aktif",
      render: (item) => formatWaktuSesi(item.terakhir_dipakai_at || item.dibuat_at),
    },
    {
      kunci: "aksi",
      judul: "Tindakan",
      render: (item) =>
        item.sesi_saat_ini ? (
          <Lencana varian="marun">Perangkat ini</Lencana>
        ) : (
          <Tombol
            varian="sekunder"
            memuat={mutasiCabut.isPending && mutasiCabut.variables === item.id}
            onClick={() => mutasiCabut.mutate(item.id)}
          >
            Cabut
          </Tombol>
        ),
    },
  ];

  return (
    <>
      <Kartu
        judul="Perangkat &amp; Sesi Aktif"
        subjudul="Kelola peramban atau perangkat yang sedang terhubung ke akun Anda."
        aksi={
          <Tombol varian="sekunder" onClick={() => setKonfirmasiSemua(true)}>
            Keluar Semua Perangkat
          </Tombol>
        }
      >
        {querySesi.isPending ? (
          <Memuat keterangan="Memuat daftar perangkat aktif..." />
        ) : querySesi.isError ? (
          <div className="space-y-3">
            <p className="text-sm text-[var(--color-bahaya)]">{pesanGalatAman(querySesi.error)}</p>
            <Tombol varian="sekunder" onClick={() => void querySesi.refetch()}>
              Muat Ulang
            </Tombol>
          </div>
        ) : (
          <TabelKartu
            keterangan="Daftar sesi aktif perangkat Anda"
            data={querySesi.data.items}
            ambilKunci={(item) => item.id}
            kolomUtama={{
              kunci: "perangkat",
              judul: "Perangkat",
              render: (item) => (
                <div className="space-y-1">
                  <p className="font-medium text-[var(--color-teks)]">
                    {ringkasUserAgent(item.user_agent)}
                  </p>
                  {item.sesi_saat_ini ? (
                    <span className="inline-block text-xs text-[var(--color-marun)]">
                      Sesi saat ini
                    </span>
                  ) : null}
                </div>
              ),
            }}
            kolomLain={kolomLain}
          />
        )}
      </Kartu>

      <Dialog
        terbuka={konfirmasiSemua}
        onTutup={() => setKonfirmasiSemua(false)}
        judul="Keluar dari Semua Perangkat?"
      >
        <div className="space-y-4">
          <p className="text-sm text-[var(--color-teks-sekunder)]">
            Semua sesi aktif, termasuk sesi pada perangkat ini, akan dicabut dan Anda harus masuk
            kembali.
          </p>
          <div className="flex flex-wrap justify-end gap-2">
            <Tombol varian="sekunder" onClick={() => setKonfirmasiSemua(false)}>
              Batal
            </Tombol>
            <Tombol
              varian="bahaya"
              memuat={mutasiKeluarSemua.isPending}
              onClick={() => mutasiKeluarSemua.mutate()}
            >
              Ya, Keluar Semua
            </Tombol>
          </div>
        </div>
      </Dialog>
    </>
  );
}
