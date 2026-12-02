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

  // Bungkus fetch untuk menyisipkan retry 401 satu kali tanpa mengulang /auth/refresh.
  const fetchDenganRefresh: typeof fetch = async (input, init) => {
    const res = await fetchDasar(input, init);
    const urlStr =
      typeof input === "string" ? input : input instanceof Request ? input.url : String(input);
    if (res.status !== 401 || urlStr.includes("/api/v1/auth/refresh")) {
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
    return fetchDasar(input, { ...init, headers });
  };

  const resolvedBaseUrl =
    konfig.baseUrl ??
    (typeof window !== "undefined" && window.location?.origin && window.location.origin !== "null"
      ? window.location.origin
      : "http://localhost");

  const client = createClient<paths>({
    baseUrl: resolvedBaseUrl,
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
