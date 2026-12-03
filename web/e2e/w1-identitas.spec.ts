import { expect, test, type Page, type Route } from "@playwright/test";

// 1x1 transparent PNG dummy untuk uji unggah gambar
const PNG_CONTOH_BASE64 =
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=";

async function jsonFulfill(route: Route, body: unknown, status = 200) {
  await route.fulfill({
    status,
    contentType: "application/json",
    body: JSON.stringify(body),
  });
}

interface MockOpsi {
  loginLangsungTerautentikasi?: boolean;
  wajib2FALogin?: boolean;
}

async function pasangMockApiW1(page: Page, opsi: MockOpsi = {}) {
  let sedangLogin = Boolean(opsi.loginLangsungTerautentikasi);
  let totpAktif = Boolean(opsi.wajib2FALogin);
  let pengajuanState: Record<string, unknown> | null = null;
  let sesiLainAda = true;

  await page.route("**/api/v1/**", async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    const path = url.pathname;
    const method = req.method();

    if (path === "/api/v1/platform/config" && method === "GET") {
      return jsonFulfill(route, {
        branding: {
          nama: "Indekos Uji",
          slogan: "Manajemen kos terpadu dari kamar hingga laporan kas",
          logo_url: "/brand/logo-mark.png",
        },
        halaman_awal: {
          judul: "Temukan kos nyaman sesuai lokasimu",
          subjudul:
            "Cari kos terdekat, filter wilayah dan harga, cek kamar tersedia, hingga pantau tagihan kos yang sedang dihuni dari satu akun.",
          judul_pemilik: "Punya kos sendiri tapi bingung pencatatan?",
          subjudul_pemilik:
            "Dari akun yang sama, beralih ke mode Pemilik untuk mencatat kamar, kontrak, pembayaran cepat, dan laporan kas secara tertib.",
          daftar_keunggulan: [
            "Status kamar dan okupansi dihitung otomatis",
            "Catat pembayaran dalam beberapa ketukan",
            "Laporan kas append-only dan deposit terpantau",
          ],
          tampil_tombol_daftar_pemilik: true,
          tampil_tombol_aktivasi_penghuni: true,
        },
      });
    }

    if (path === "/api/v1/auth/daftar" && method === "POST") {
      return jsonFulfill(
        route,
        { pesan: "Jika email sah, tautan verifikasi telah dikirim ke kotak masuk Anda." },
        202,
      );
    }

    if (path === "/api/v1/auth/verifikasi-email" && method === "POST") {
      return jsonFulfill(route, { pesan: "Alamat email Anda berhasil diverifikasi." });
    }

    if (path === "/api/v1/auth/masuk" && method === "POST") {
      if (opsi.wajib2FALogin) {
        return jsonFulfill(route, {
          membutuhkan_2fa: true,
          tantangan_token: "tantangan-e2e-2fa",
        });
      }
      sedangLogin = true;
      return jsonFulfill(route, {
        membutuhkan_2fa: false,
        sesi: {
          access_token: "access-e2e-1",
          kedaluwarsa_at: "2026-12-03T12:00:00Z",
          akun: {
            id: "akun-e2e-1",
            nama: "Sari Pengelola",
            email: "sari@example.invalid",
            email_terverifikasi: true,
            totp_aktif: totpAktif,
          },
        },
      });
    }

    if (path === "/api/v1/auth/masuk/2fa" && method === "POST") {
      sedangLogin = true;
      return jsonFulfill(route, {
        access_token: "access-e2e-2fa",
        kedaluwarsa_at: "2026-12-03T12:00:00Z",
        akun: {
          id: "akun-e2e-1",
          nama: "Sari Pengelola",
          email: "sari@example.invalid",
          email_terverifikasi: true,
          totp_aktif: true,
        },
      });
    }

    if (path === "/api/v1/auth/refresh" && method === "POST") {
      if (!sedangLogin) {
        return jsonFulfill(route, { kode: "tidak_terautentikasi", pesan: "Sesi berakhir" }, 401);
      }
      return jsonFulfill(route, {
        access_token: "access-e2e-refreshed",
        kedaluwarsa_at: "2026-12-03T12:00:00Z",
        akun: {
          id: "akun-e2e-1",
          nama: "Sari Pengelola",
          email: "sari@example.invalid",
          email_terverifikasi: true,
          totp_aktif: totpAktif,
        },
      });
    }

    if (path === "/api/v1/auth/keluar" && method === "POST") {
      sedangLogin = false;
      return jsonFulfill(route, { pesan: "Berhasil keluar" });
    }

    if (path === "/api/v1/me" && method === "GET") {
      return jsonFulfill(route, {
        akun: {
          id: "akun-e2e-1",
          nama: "Sari Pengelola",
          email: "sari@example.invalid",
          email_terverifikasi: true,
          totp_aktif: totpAktif,
        },
        keanggotaan: [],
      });
    }

    if (path === "/api/v1/me/2fa/daftar" && method === "POST") {
      return jsonFulfill(route, {
        secret: "JBSWY3DPEHPK3PXP",
        url_otpauth:
          "otpauth://totp/Indekos%20Uji:sari@example.invalid?secret=JBSWY3DPEHPK3PXP&issuer=Indekos%20Uji",
      });
    }

    if (path === "/api/v1/me/2fa/konfirmasi" && method === "POST") {
      totpAktif = true;
      return jsonFulfill(route, {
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

    if (path === "/api/v1/me/sesi" && method === "GET") {
      const items = [
        {
          id: "sesi-kini",
          kanal: "web",
          user_agent: "Microsoft Edge 158 Windows",
          ip: "127.0.0.1",
          dibuat_at: "2026-12-03T01:00:00Z",
          terakhir_dipakai_at: "2026-12-03T02:00:00Z",
          kedaluwarsa_at: "2026-12-10T01:00:00Z",
          sesi_saat_ini: true,
        },
      ];
      if (sesiLainAda) {
        items.push({
          id: "sesi-hp",
          kanal: "mobile",
          user_agent: "Perangkat Seluler Uji",
          ip: "192.0.2.55",
          dibuat_at: "2026-12-02T01:00:00Z",
          terakhir_dipakai_at: "2026-12-02T05:00:00Z",
          kedaluwarsa_at: "2026-12-10T01:00:00Z",
          sesi_saat_ini: false,
        });
      }
      return jsonFulfill(route, { items });
    }

    if (path === "/api/v1/me/sesi/sesi-hp" && method === "DELETE") {
      sesiLainAda = false;
      return jsonFulfill(route, { pesan: "Sesi berhasil dicabut" });
    }

    if (path === "/api/v1/onboarding/owner" && method === "GET") {
      if (!pengajuanState) {
        return jsonFulfill(
          route,
          { kode: "belum_ada_pengajuan", pesan: "Belum ada pengajuan pemilik kos" },
          404,
        );
      }
      return jsonFulfill(route, pengajuanState);
    }

    if (path === "/api/v1/onboarding/owner/draf" && method === "PUT") {
      const prevDocs = Array.isArray(pengajuanState?.dokumen)
        ? (pengajuanState.dokumen as unknown[])
        : [];
      pengajuanState = {
        id: "pengajuan-e2e-1",
        status: "draf",
        nama_ktp: "Sari Pengelola",
        jenis_pemilik: "perorangan",
        alamat_domisili: "Jl. Kemang Uji No. 1",
        nomor_wa: "081200000001",
        ktp_terisi: true,
        nama_properti: "Kos Anggrek Uji",
        alamat_properti: "Jl. Anggrek No. 8",
        perkiraan_kamar: 12,
        kontak_properti: "",
        dokumen: prevDocs,
      };
      return jsonFulfill(route, pengajuanState);
    }

    if (path === "/api/v1/onboarding/owner/dokumen" && method === "POST") {
      const prevDocs = Array.isArray(pengajuanState?.dokumen)
        ? (pengajuanState.dokumen as Array<Record<string, unknown>>)
        : [];
      const bodyRaw = req.postData() ?? "";
      const matchJenis = /name="jenis"\r?\n\r?\n([a-z_]+)/.exec(bodyRaw);
      const jenisUrut = ["pas_foto", "ktp", "foto_depan", "bukti_kepemilikan"];
      const jenis = matchJenis?.[1] ?? jenisUrut[prevDocs.length] ?? "bukti_kepemilikan";
      const doc = {
        id: `dok-e2e-${prevDocs.length + 1}-${jenis}`,
        jenis,
        mime: "image/png",
        ukuran: 150,
        dibuat_at: "2026-12-03T01:05:00Z",
      };
      if (pengajuanState) {
        pengajuanState = {
          ...pengajuanState,
          dokumen: [...prevDocs, doc],
        };
      }
      return jsonFulfill(route, doc, 201);
    }

    if (path === "/api/v1/onboarding/owner/kirim" && method === "POST") {
      pengajuanState = {
        ...(pengajuanState ?? {}),
        status: "menunggu_review",
      };
      return jsonFulfill(route, pengajuanState);
    }

    return jsonFulfill(route, {}, 404);
  });

  await page.route("**/healthz", (r) => jsonFulfill(r, { status: "ok" }));
  await page.route("**/readyz", (r) => jsonFulfill(r, { status: "siap", database: "terhubung" }));
}

test("alur publik halaman awal, daftar, verifikasi email, masuk, profil, dan keluar", async ({
  page,
}) => {
  await pasangMockApiW1(page);

  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "Temukan kos nyaman sesuai lokasimu" }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "Punya kos sendiri tapi bingung pencatatan?" }),
  ).toBeVisible();

  await page.getByRole("link", { name: "Daftar Akun" }).first().click();
  await expect(page).toHaveURL(/\/daftar$/);

  await page.getByLabel(/Nama lengkap/i).fill("Sari Pengelola");
  await page.getByLabel(/Alamat email/i).fill("sari@example.invalid");
  await page.getByLabel(/^Kata sandi/i).fill("sandiaman123");
  await page.getByRole("button", { name: "Daftar Akun" }).click();

  await expect(page.getByText(/tautan verifikasi telah dikirim/i)).toBeVisible();

  await page.goto("/verifikasi-email?token=tok-verif-e2e");
  await expect(page.getByText("Alamat email Anda berhasil diverifikasi.")).toBeVisible();
  await page.getByRole("link", { name: "Masuk ke Akun" }).click();

  await expect(page).toHaveURL(/\/masuk$/);
  await page.getByLabel(/Email atau nomor HP/i).fill("sari@example.invalid");
  await page.getByLabel(/^Kata sandi/i).fill("sandiaman123");
  await page.getByRole("button", { name: "Masuk" }).click();

  await expect(page.getByRole("heading", { name: /Halo, Sari Pengelola/i })).toBeVisible();
  await page.getByRole("link", { name: "Profil" }).first().click();
  await expect(page).toHaveURL(/\/profil$/);

  await page.getByRole("button", { name: "Keluar Sesi" }).click();
  await expect(page.getByRole("heading", { name: "Masuk ke Akun" })).toBeVisible();
  await page.getByRole("link", { name: /Indekos Uji/i }).click();
  await expect(
    page.getByRole("heading", { name: "Temukan kos nyaman sesuai lokasimu" }),
  ).toBeVisible();
});

test("alur klik Mulai Kelola Kos saat belum login menjaga pesan konteks dan redirect ke /daftar-pemilik", async ({
  page,
}) => {
  await pasangMockApiW1(page);

  await page.goto("/");
  await page.getByRole("link", { name: "Mulai Kelola Kos" }).first().click();

  await expect(page).toHaveURL(/\/masuk$/);
  await expect(
    page.getByText(/Masuk dengan akun Anda, atau daftar akun gratis dulu/i),
  ).toBeVisible();

  await page.getByRole("link", { name: "Daftar sekarang" }).click();
  await expect(page).toHaveURL(/\/daftar$/);
  await expect(
    page.getByText(/Masuk dengan akun Anda, atau daftar akun gratis dulu/i),
  ).toBeVisible();

  await page.getByRole("link", { name: "Masuk di sini" }).click();
  await expect(page).toHaveURL(/\/masuk$/);
  await page.getByLabel(/Email atau nomor HP/i).fill("sari@example.invalid");
  await page.getByLabel(/^Kata sandi/i).fill("sandiaman123");
  await page.getByRole("button", { name: "Masuk" }).click();

  await expect(page).toHaveURL(/\/daftar-pemilik$/);
});

test("alur aktivasi 2FA QR Code, kode cadangan, login tantangan 2FA, dan cabut perangkat", async ({
  page,
}) => {
  await pasangMockApiW1(page);

  await page.goto("/masuk");
  await page.getByLabel(/Email atau nomor HP/i).fill("sari@example.invalid");
  await page.getByLabel(/^Kata sandi/i).fill("sandiaman123");
  await page.getByRole("button", { name: "Masuk" }).click();

  await page.getByRole("link", { name: "Profil" }).first().click();
  await page.getByRole("button", { name: "Aktifkan 2FA" }).click();

  const qrImg = page.getByAltText("Kode QR aplikasi autentikator 2FA");
  await expect(qrImg).toBeVisible();
  const src = await qrImg.getAttribute("src");
  expect(src).toMatch(/^data:image\/png;base64,/);

  await page.getByLabel(/Masukkan kode 6 digit/i).fill("123456");
  await page.getByRole("button", { name: /Verifikasi & Aktifkan 2FA/i }).click();
  await expect(page.getByText("Simpan 8 Kode Cadangan Ini")).toBeVisible();
  await expect(page.getByText("1111-AAAA")).toBeVisible();

  await expect(page.getByText("Perangkat Seluler Uji")).toBeVisible();
  await page.getByRole("button", { name: "Cabut" }).click();
  await expect(page.getByText("Perangkat Seluler Uji")).toBeHidden();

  // Uji login ulang saat 2FA aktif
  await pasangMockApiW1(page, { wajib2FALogin: true });
  await page.getByRole("button", { name: "Keluar Sesi" }).click();
  await page.goto("/masuk");
  await page.getByLabel(/Email atau nomor HP/i).fill("sari@example.invalid");
  await page.getByLabel(/^Kata sandi/i).fill("sandiaman123");
  await page.getByRole("button", { name: "Masuk" }).click();

  await expect(page.getByRole("heading", { name: "Verifikasi Dua Langkah" })).toBeVisible();
  await page.getByLabel(/Kode autentikator 6 digit/i).fill("654321");
  await page.getByRole("button", { name: /Verifikasi & Masuk/i }).click();
  await expect(page.getByRole("heading", { name: /Halo, Sari Pengelola/i })).toBeVisible();
});

test("alur wizard pendaftaran pemilik kos dari draf sampai terkirim menunggu_review", async ({
  page,
}) => {
  await pasangMockApiW1(page);

  await page.goto("/masuk");
  await page.getByLabel(/Email atau nomor HP/i).fill("sari@example.invalid");
  await page.getByLabel(/^Kata sandi/i).fill("sandiaman123");
  await page.getByRole("button", { name: "Masuk" }).click();

  await page.getByRole("link", { name: "Daftar sebagai Pemilik Kos" }).first().click();
  await expect(page).toHaveURL(/\/daftar-pemilik$/);

  await page.getByLabel(/Nama lengkap sesuai KTP/i).fill("Sari Pengelola");
  await page.getByLabel(/Alamat domisili saat ini/i).fill("Jl. Kemang Uji No. 1");
  await page.getByLabel(/Nomor WhatsApp aktif/i).fill("081200000001");
  await page.getByLabel(/Nomor Induk Kependudukan/i).fill("3201000000000001");
  await page.getByRole("button", { name: "Lanjut ke Data Properti" }).click();

  await page.getByLabel(/Nama properti kos/i).fill("Kos Anggrek Uji");
  await page.getByLabel(/Alamat lengkap properti/i).fill("Jl. Anggrek No. 8");
  await page.getByLabel(/Perkiraan jumlah kamar/i).fill("12");
  await page.getByRole("button", { name: /Simpan & Lanjut Unggah Dokumen/i }).click();

  await expect(page.getByText("Langkah 3: Unggah Dokumen Verifikasi")).toBeVisible();
  const pngBuffer = Buffer.from(PNG_CONTOH_BASE64, "base64");
  const fileInputs = page.locator('input[type="file"][accept*="pdf"]');
  const count = await fileInputs.count();
  expect(count).toBe(4);
  for (let i = 0; i < count; i++) {
    const tungguUnggah = page.waitForResponse(
      (res) => res.url().includes("/api/v1/onboarding/owner/dokumen") && res.status() === 201,
    );
    await fileInputs.nth(i).setInputFiles({
      name: `dok-${i + 1}.png`,
      mimeType: "image/png",
      buffer: pngBuffer,
    });
    await tungguUnggah;
  }

  await page.getByRole("button", { name: /Lanjut ke Tinjau & Kirim/i }).click();
  await page.getByRole("button", { name: "Kirim Pengajuan" }).click();
  await page.getByRole("button", { name: "Ya, Kirim Sekarang" }).click();

  await expect(page.getByRole("heading", { name: "Status Pendaftaran Pemilik Kos" })).toBeVisible();
  await expect(page.getByText("Menunggu Review")).toBeVisible();
});

test("audit adaptif viewport (360, 768, 1280) dan skala zoom (80%–150%) tanpa overflow atau galat konsol", async ({
  page,
}) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (msg) => {
    if (msg.type() === "error") {
      const locUrl = msg.location().url ?? "";
      // GET /api/v1/onboarding/owner memang mengembalikan 404 belum_ada_pengajuan sebelum mendaftar
      if (locUrl.includes("/api/v1/onboarding/owner") && msg.text().includes("404")) {
        return;
      }
      errors.push(`${msg.text()} (${locUrl})`);
    }
  });

  await pasangMockApiW1(page);

  const viewports = [
    { width: 360, height: 800 },
    { width: 768, height: 1024 },
    { width: 1280, height: 800 },
  ];
  const zoomScales = [0.8, 1, 1.25, 1.5];

  // Halaman publik (anonim)
  for (const vp of viewports) {
    await page.setViewportSize(vp);
    for (const rute of ["/", "/masuk", "/daftar"]) {
      await page.goto(rute);
      await page.waitForLoadState("networkidle");
      for (const zoom of zoomScales) {
        await page.evaluate((z) => {
          document.documentElement.style.zoom = String(z);
        }, zoom);
        const cek = await page.evaluate(() => {
          const overflow = document.documentElement.scrollWidth > window.innerWidth + 1;
          const tombol = Array.from(document.querySelectorAll("button, a[role='button'], nav a"))
            .filter((el) => {
              const r = el.getBoundingClientRect();
              return r.width > 0 && r.height > 0 && getComputedStyle(el).display !== "none";
            })
            .map((el) => el.getBoundingClientRect().height);
          const minTinggi = tombol.length ? Math.min(...tombol) : 44;
          return {
            overflow,
            scrollWidth: document.documentElement.scrollWidth,
            innerWidth: window.innerWidth,
            minTinggi,
          };
        });
        expect(
          cek.overflow,
          `Overflow pada ${rute} viewport ${vp.width}x${vp.height} zoom ${zoom}: scroll=${cek.scrollWidth} inner=${cek.innerWidth}`,
        ).toBe(false);
        expect(
          cek.minTinggi,
          `Target sentuh < 44px pada ${rute} viewport ${vp.width}x${vp.height} zoom ${zoom}`,
        ).toBeGreaterThanOrEqual(44 * Math.min(zoom, 1) - 1);
      }
      await page.evaluate(() => {
        document.documentElement.style.zoom = "1";
      });
    }
  }

  // Halaman terlindungi (terautentikasi)
  await page.goto("/masuk");
  await page.getByLabel(/Email atau nomor HP/i).fill("sari@example.invalid");
  await page.getByLabel(/^Kata sandi/i).fill("sandiaman123");
  await page.getByRole("button", { name: "Masuk" }).click();
  await expect(page.getByRole("heading", { name: /Halo, Sari Pengelola/i })).toBeVisible();

  for (const vp of viewports) {
    await page.setViewportSize(vp);
    for (const rute of ["/profil", "/daftar-pemilik"]) {
      await page.goto(rute);
      await page.waitForLoadState("networkidle");
      for (const zoom of zoomScales) {
        await page.evaluate((z) => {
          document.documentElement.style.zoom = String(z);
        }, zoom);
        const overflow = await page.evaluate(
          () => document.documentElement.scrollWidth > window.innerWidth + 1,
        );
        expect(
          overflow,
          `Overflow pada ${rute} viewport ${vp.width}x${vp.height} zoom ${zoom}`,
        ).toBe(false);
      }
      await page.evaluate(() => {
        document.documentElement.style.zoom = "1";
      });
    }

    // Pastikan navigasi tablet (768x1024) dan sidebar desktop (1280x800) bebas dead-link
    if (vp.width === 768) {
      await page.goto("/");
      await expect(page.getByRole("navigation", { name: "Navigasi tablet" })).toBeVisible();
    } else if (vp.width === 1280) {
      await page.goto("/");
      await expect(page.getByText("Segera hadir").first()).toBeVisible();
    }
  }

  expect(errors, `Galat konsol/halaman ditemukan: ${errors.join("; ")}`).toEqual([]);
});
