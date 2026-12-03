export interface OpsiKompresGambar {
  maxDimensi?: number;
  kualitas?: number;
}

function gantiEkstensiKeJpg(nama: string): string {
  const idx = nama.lastIndexOf(".");
  if (idx <= 0) return `${nama}.jpg`;
  return `${nama.slice(0, idx)}.jpg`;
}

/**
 * Mengompres berkas gambar di peramban sebelum unggah (JPEG maks 1600px, kualitas 0.82).
 * Berkas PDF dan tipe non-gambar dikembalikan apa adanya.
 */
export async function kompresGambarSebelumUnggah(
  file: File,
  opsi?: OpsiKompresGambar,
): Promise<File> {
  if (file.type === "application/pdf" || !file.type.startsWith("image/")) {
    return file;
  }
  if (typeof createImageBitmap !== "function" || typeof document === "undefined") {
    return file;
  }

  const maxDimensi = opsi?.maxDimensi ?? 1600;
  const kualitas = opsi?.kualitas ?? 0.82;

  let bitmap: ImageBitmap | null = null;
  try {
    bitmap = await createImageBitmap(file);
    const sisiTerpanjang = Math.max(bitmap.width, bitmap.height);
    const perluResize = sisiTerpanjang > maxDimensi;
    const skala = perluResize ? maxDimensi / sisiTerpanjang : 1;
    const lebar = Math.max(1, Math.round(bitmap.width * skala));
    const tinggi = Math.max(1, Math.round(bitmap.height * skala));

    const canvas = document.createElement("canvas");
    canvas.width = lebar;
    canvas.height = tinggi;
    const ctx = canvas.getContext("2d");
    if (!ctx) {
      return file;
    }
    ctx.drawImage(bitmap, 0, 0, lebar, tinggi);

    const blob = await new Promise<Blob | null>((resolve) => {
      canvas.toBlob((hasil) => resolve(hasil), "image/jpeg", kualitas);
    });
    if (!blob) {
      return file;
    }

    if (blob.size < file.size || perluResize || file.type !== "image/jpeg") {
      return new File([blob], gantiEkstensiKeJpg(file.name), {
        type: "image/jpeg",
        lastModified: file.lastModified,
      });
    }
    return file;
  } catch {
    return file;
  } finally {
    bitmap?.close();
  }
}
