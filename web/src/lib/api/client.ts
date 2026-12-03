import createClient, { type Middleware } from "openapi-fetch";
import { ApiError, parseApiError } from "./errors";
import type { paths } from "./schema";

export interface KonfigurasiClient {
  baseUrl?: string;
  getAccessToken: () => string | null;
  refreshAccessToken: () => Promise<string | null>;
  onUnauthorized?: () => void;
  fetchImpl?: typeof fetch;
}

/**
 * Menghasilkan kunci idempotensi unik untuk setiap aksi uang (klik ganda aman).
 */
export function buatIdempotencyKey(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `idk-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`;
}

/**
 * Membuat klien OpenAPI bertipe penuh dengan penyisipan token memori dan
 * penyegaran senyap satu kali saat menerima respons 401.
 */
export function buatApiClient(konfig: KonfigurasiClient) {
  const fetchDasar =
    konfig.fetchImpl ?? ((...args: Parameters<typeof fetch>) => globalThis.fetch(...args));
  let refreshBerjalan: Promise<string | null> | null = null;

  const segarkanSekali = async (): Promise<string | null> => {
    if (!refreshBerjalan) {
      refreshBerjalan = konfig.refreshAccessToken().finally(() => {
        refreshBerjalan = null;
      });
    }
    return refreshBerjalan;
  };

  // Bungkus fetch untuk menyisipkan retry 401 satu kali tanpa mengulang rute /api/v1/auth/*.
  const fetchDenganRefresh: typeof fetch = async (input, init) => {
    const res = await fetchDasar(input, init);
    const urlStr =
      typeof input === "string" ? input : input instanceof Request ? input.url : String(input);
    if (res.status !== 401 || urlStr.includes("/api/v1/auth/")) {
      return res;
    }

    const tokenBaru = await segarkanSekali();
    if (!tokenBaru) {
      konfig.onUnauthorized?.();
      return res;
    }

    if (input instanceof Request) {
      const ulang = new Request(input, init);
      ulang.headers.set("Authorization", `Bearer ${tokenBaru}`);
      return fetchDasar(ulang);
    }
    const headers = new Headers(init?.headers);
    headers.set("Authorization", `Bearer ${tokenBaru}`);
    return fetchDasar(input, { ...init, credentials: "include", headers });
  };

  const resolvedBaseUrl =
    konfig.baseUrl ??
    (typeof window !== "undefined" && window.location?.origin && window.location.origin !== "null"
      ? window.location.origin
      : "http://localhost");

  const client = createClient<paths>({
    baseUrl: resolvedBaseUrl,
    credentials: "include",
    fetch: fetchDenganRefresh,
  });

  const authMiddleware: Middleware = {
    onRequest({ request }) {
      const token = konfig.getAccessToken();
      if (token) {
        request.headers.set("Authorization", `Bearer ${token}`);
      }
      return request;
    },
  };

  client.use(authMiddleware);
  return client;
}

/**
 * Mengonversi hasil openapi-fetch { data, error, response } menjadi data atau ApiError.
 */
export function unwrapApi<T>(hasil: { data?: T; error?: unknown; response: Response }): T {
  if (!hasil.response.ok || hasil.error !== undefined) {
    throw parseApiError(hasil.response.status, hasil.error);
  }
  if (hasil.data === undefined) {
    throw new ApiError(hasil.response.status, "respons_kosong", "Respons server kosong");
  }
  return hasil.data;
}

/**
 * Permintaan penyegaran cookie HttpOnly sesuai SAAS-KEPUTUSAN-V3 bagian 3.
 */
export async function panggilRefreshCookie(
  fetchImpl: typeof fetch = (...args) => globalThis.fetch(...args),
): Promise<{ accessToken: string } | null> {
  const res = await fetchImpl("/api/v1/auth/refresh", {
    method: "POST",
    credentials: "include",
    headers: {
      "X-Requested-With": "XMLHttpRequest",
      "Content-Type": "application/json",
    },
  });
  if (!res.ok) {
    return null;
  }
  const body = (await res.json()) as unknown;
  if (
    typeof body === "object" &&
    body !== null &&
    "access_token" in body &&
    typeof (body as { access_token: unknown }).access_token === "string"
  ) {
    return { accessToken: (body as { access_token: string }).access_token };
  }
  return null;
}

/**
 * Mengakhiri sesi cookie refresh HttpOnly pada server.
 */
export async function panggilKeluarCookie(
  fetchImpl: typeof fetch = (...args) => globalThis.fetch(...args),
): Promise<void> {
  await fetchImpl("/api/v1/auth/keluar", {
    method: "POST",
    credentials: "include",
    headers: {
      "X-Requested-With": "XMLHttpRequest",
      "Content-Type": "application/json",
    },
  });
}

export interface OpsiUnggahMultipart {
  path: string;
  formData: FormData;
  getAccessToken: () => string | null;
  refreshAccessToken?: () => Promise<string | null>;
  onUnauthorized?: () => void;
  onProgress?: (persen: number) => void;
}

function kirimXHR(
  path: string,
  formData: FormData,
  token: string | null,
  onProgress?: (persen: number) => void,
): Promise<{ status: number; bodyText: string }> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open("POST", path, true);
    xhr.withCredentials = true;
    if (token) {
      xhr.setRequestHeader("Authorization", `Bearer ${token}`);
    }
    xhr.upload.onprogress = (ev) => {
      if (ev.lengthComputable && ev.total > 0 && onProgress) {
        onProgress(Math.min(100, Math.round((ev.loaded / ev.total) * 100)));
      }
    };
    xhr.onload = () => {
      resolve({ status: xhr.status, bodyText: xhr.responseText ?? "" });
    };
    xhr.onerror = () => {
      reject(new ApiError(0, "jaringan_gagal", "Koneksi terputus saat mengunggah berkas."));
    };
    xhr.onabort = () => {
      reject(new ApiError(0, "dibatalkan", "Unggahan dibatalkan."));
    };
    xhr.send(formData);
  });
}

/**
 * Mengunggah form multipart dengan pelaporan kemajuan berbasis XMLHttpRequest
 * serta penyegaran token 401 satu kali.
 */
export async function unggahMultipart<T>(opsi: OpsiUnggahMultipart): Promise<T> {
  let hasil = await kirimXHR(opsi.path, opsi.formData, opsi.getAccessToken(), opsi.onProgress);

  if (hasil.status === 401 && opsi.refreshAccessToken) {
    const tokenBaru = await opsi.refreshAccessToken();
    if (!tokenBaru) {
      opsi.onUnauthorized?.();
    } else {
      hasil = await kirimXHR(opsi.path, opsi.formData, tokenBaru, opsi.onProgress);
    }
  }

  let parsed: unknown = null;
  if (hasil.bodyText) {
    try {
      parsed = JSON.parse(hasil.bodyText) as unknown;
    } catch {
      parsed = null;
    }
  }

  if (hasil.status < 200 || hasil.status >= 300) {
    throw parseApiError(hasil.status, parsed);
  }
  if (parsed === null) {
    throw new ApiError(hasil.status, "respons_kosong", "Respons unggahan kosong");
  }
  return parsed as T;
}
