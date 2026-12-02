import { describe, expect, it, vi } from "vitest";
import { buatApiClient, buatIdempotencyKey, panggilRefreshCookie, unwrapApi } from "./client";
import { ApiError } from "./errors";

describe("klien OpenAPI dan penanganan galat seragam", () => {
  it("menghasilkan Idempotency-Key unik", () => {
    const k1 = buatIdempotencyKey();
    const k2 = buatIdempotencyKey();
    expect(k1.length).toBeGreaterThan(8);
    expect(k1).not.toBe(k2);
  });

  it("memetakan galat 402 fitur_berbayar dan batas_paket ke ApiError", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(
        JSON.stringify({
          kode: "fitur_berbayar",
          pesan: "Fitur ini hanya tersedia pada paket berbayar",
          detail: { fitur: "laundry" },
        }),
        { status: 402, headers: { "Content-Type": "application/json" } },
      ),
    );

    const api = buatApiClient({
      getAccessToken: () => "tok-1",
      refreshAccessToken: async () => null,
      fetchImpl: fetchMock,
    });

    const res = await api.GET("/readyz");
    expect(() => unwrapApi(res)).toThrow(ApiError);
    try {
      unwrapApi(res);
    } catch (e) {
      const err = e as ApiError;
      expect(err.status).toBe(402);
      expect(err.apakahFiturBerbayar).toBe(true);
      expect(err.apakahBatasPaket).toBe(false);
      expect(err.detail).toEqual({ fitur: "laundry" });
    }
  });

  it("menyegarkan token satu kali pada 401 dan memanggil onUnauthorized bila gagal", async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValueOnce(new Response("{}", { status: 401 }))
      .mockResolvedValueOnce(
        new Response(JSON.stringify({ status: "ok" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      );

    let token = "tok-lama";
    const refreshMock = vi.fn(async () => {
      token = "tok-baru";
      return token;
    });
    const onUnauthorized = vi.fn();

    const api = buatApiClient({
      getAccessToken: () => token,
      refreshAccessToken: refreshMock,
      onUnauthorized,
      fetchImpl: fetchMock,
    });

    const data = unwrapApi(await api.GET("/healthz"));
    expect(data.status).toBe("ok");
    expect(refreshMock).toHaveBeenCalledTimes(1);
    expect(onUnauthorized).not.toHaveBeenCalled();

    // Skenario refresh gagal -> onUnauthorized dipanggil
    const fetch401 = vi.fn<typeof fetch>().mockResolvedValue(new Response("{}", { status: 401 }));
    const apiGagal = buatApiClient({
      getAccessToken: () => "tok-lama",
      refreshAccessToken: async () => null,
      onUnauthorized,
      fetchImpl: fetch401,
    });
    await apiGagal.GET("/healthz");
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
  });

  it("mengirim header X-Requested-With dan credentials include saat refresh cookie", async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      new Response(JSON.stringify({ access_token: "baru" }), {
        status: 200,
        headers: { "Content-Type": "application/json" },
      }),
    );

    const hasil = await panggilRefreshCookie(fetchMock);
    expect(hasil).toEqual({ accessToken: "baru" });
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/v1/auth/refresh",
      expect.objectContaining({
        method: "POST",
        credentials: "include",
        headers: expect.objectContaining({ "X-Requested-With": "XMLHttpRequest" }),
      }),
    );
  });
});
