import { describe, expect, it } from "vitest";
import { formatRupiah, formatTanggalProperti, terbilangRupiah } from "./format";

describe("format uang dan tanggal properti", () => {
  it("memformat rupiah tanpa desimal", () => {
    expect(formatRupiah(0)).toMatch(/Rp\s*0/);
    expect(formatRupiah(2_532_000)).toMatch(/Rp\s*2\.532\.000/);
    expect(formatRupiah(-50_000)).toMatch(/-\s*Rp\s*50\.000|Rp\s*-50\.000/);
  });

  it("menjaga tanggal sewa konsisten pada zona properti", () => {
    expect(formatTanggalProperti("2026-11-21", "Asia/Jakarta")).toContain("21 Nov 2026");
    expect(formatTanggalProperti("2026-11-21", "Asia/Jayapura")).toContain("21 Nov 2026");
    // 2026-11-21T18:30:00Z = 22 Nov 01:30 WIB, 03:30 WIT
    expect(formatTanggalProperti("2026-11-21T18:30:00Z", "Asia/Jakarta")).toContain("22 Nov 2026");
  });

  it("menghasilkan terbilang rupiah pada kasus tepi", () => {
    expect(terbilangRupiah(0)).toBe("nol rupiah");
    expect(terbilangRupiah(11)).toBe("sebelas rupiah");
    expect(terbilangRupiah(100)).toBe("seratus rupiah");
    expect(terbilangRupiah(1_000)).toBe("seribu rupiah");
    expect(terbilangRupiah(2_532_000)).toBe("dua juta lima ratus tiga puluh dua ribu rupiah");
    expect(terbilangRupiah(1_000_000_000)).toBe("satu miliar rupiah");
  });
});
