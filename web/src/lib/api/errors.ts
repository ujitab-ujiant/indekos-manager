import type { components } from "./schema";

export type ErrorResponse = components["schemas"]["ErrorResponse"];

export class ApiError extends Error {
  readonly status: number;
  readonly kode: string;
  readonly pesan: string;
  readonly detail?: Record<string, unknown>;

  constructor(status: number, kode: string, pesan: string, detail?: Record<string, unknown>) {
    super(pesan);
    this.name = "ApiError";
    this.status = status;
    this.kode = kode;
    this.pesan = pesan;
    this.detail = detail;
  }

  get apakahFiturBerbayar(): boolean {
    return this.status === 402 && this.kode === "fitur_berbayar";
  }

  get apakahBatasPaket(): boolean {
    return this.status === 402 && this.kode === "batas_paket";
  }
}

function isObject(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null && !Array.isArray(v);
}

export function parseApiError(status: number, payload: unknown): ApiError {
  if (isObject(payload)) {
    const kode = typeof payload.kode === "string" && payload.kode ? payload.kode : "galat_api";
    const pesan =
      typeof payload.pesan === "string" && payload.pesan
        ? payload.pesan
        : "Permintaan tidak dapat diproses";
    const detail = isObject(payload.detail) ? payload.detail : undefined;
    return new ApiError(status, kode, pesan, detail);
  }
  return new ApiError(status, "galat_api", "Terjadi kesalahan saat menghubungi server");
}

export function pesanGalatAman(err: unknown): string {
  if (err instanceof ApiError) {
    return err.pesan;
  }
  return "Tidak dapat terhubung ke server. Periksa koneksi Anda lalu coba lagi.";
}
