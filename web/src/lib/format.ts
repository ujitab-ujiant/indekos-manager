const formatIDR = new Intl.NumberFormat("id-ID", {
  style: "currency",
  currency: "IDR",
  maximumFractionDigits: 0,
});

const formatAngka = new Intl.NumberFormat("id-ID", {
  maximumFractionDigits: 0,
});

/**
 * Memformat bilangan bulat rupiah ke tampilan standar Indonesia (mis. "Rp 2.500.000").
 */
export function formatRupiah(nominal: number): string {
  if (!Number.isFinite(nominal)) {
    return formatIDR.format(0);
  }
  return formatIDR.format(Math.trunc(nominal));
}

export function formatAngkaID(nilai: number): string {
  if (!Number.isFinite(nilai)) {
    return "0";
  }
  return formatAngka.format(Math.trunc(nilai));
}

/**
 * Memformat tanggal atau timestamp menggunakan zona waktu properti (bawaan Asia/Jakarta).
 * Untuk tanggal murni "YYYY-MM-DD", dipakai tengah hari UTC agar tidak bergeser hari.
 */
export function formatTanggalProperti(input: string | Date, zonaWaktu = "Asia/Jakarta"): string {
  let d: Date;
  if (input instanceof Date) {
    d = input;
  } else if (/^\d{4}-\d{2}-\d{2}$/.test(input)) {
    const [thn, bln, tgl] = input.split("-").map(Number);
    d = new Date(Date.UTC(thn!, (bln ?? 1) - 1, tgl ?? 1, 12, 0, 0));
  } else {
    d = new Date(input);
  }
  if (Number.isNaN(d.getTime())) {
    return "-";
  }
  return new Intl.DateTimeFormat("id-ID", {
    timeZone: zonaWaktu,
    day: "numeric",
    month: "short",
    year: "numeric",
  }).format(d);
}

const SATUAN = [
  "",
  "satu",
  "dua",
  "tiga",
  "empat",
  "lima",
  "enam",
  "tujuh",
  "delapan",
  "sembilan",
  "sepuluh",
  "sebelas",
] as const;

function terbilangDasar(n: number): string {
  if (n < 12) return SATUAN[n] ?? "";
  if (n < 20) return `${terbilangDasar(n - 10)} belas`;
  if (n < 100) {
    const sisa = n % 10;
    return `${terbilangDasar(Math.floor(n / 10))} puluh${sisa ? ` ${terbilangDasar(sisa)}` : ""}`;
  }
  if (n < 200) {
    const sisa = n - 100;
    return `seratus${sisa ? ` ${terbilangDasar(sisa)}` : ""}`;
  }
  if (n < 1000) {
    const sisa = n % 100;
    return `${terbilangDasar(Math.floor(n / 100))} ratus${sisa ? ` ${terbilangDasar(sisa)}` : ""}`;
  }
  if (n < 2000) {
    const sisa = n - 1000;
    return `seribu${sisa ? ` ${terbilangDasar(sisa)}` : ""}`;
  }
  if (n < 1_000_000) {
    const sisa = n % 1000;
    return `${terbilangDasar(Math.floor(n / 1000))} ribu${sisa ? ` ${terbilangDasar(sisa)}` : ""}`;
  }
  if (n < 1_000_000_000) {
    const sisa = n % 1_000_000;
    return `${terbilangDasar(Math.floor(n / 1_000_000))} juta${sisa ? ` ${terbilangDasar(sisa)}` : ""}`;
  }
  const sisa = n % 1_000_000_000;
  return `${terbilangDasar(Math.floor(n / 1_000_000_000))} miliar${sisa ? ` ${terbilangDasar(sisa)}` : ""}`;
}

export function terbilangRupiah(nominal: number): string {
  const bulat = Math.trunc(nominal);
  if (!Number.isFinite(bulat) || bulat === 0) {
    return "nol rupiah";
  }
  if (bulat < 0) {
    return `minus ${terbilangDasar(Math.abs(bulat))} rupiah`;
  }
  return `${terbilangDasar(bulat)} rupiah`;
}
