-- +goose Up
update pengaturan_platform
set nilai = '{"judul":"Temukan kos nyaman sesuai lokasimu","subjudul":"Cari kos terdekat, filter wilayah dan harga, cek kamar tersedia, hingga pantau tagihan kos yang sedang dihuni dari satu akun.","judul_pemilik":"Punya kos sendiri tapi bingung pencatatan?","subjudul_pemilik":"Dari akun yang sama, beralih ke mode Pemilik untuk mencatat kamar, kontrak, pembayaran cepat, dan laporan kas secara tertib.","daftar_keunggulan":["Status kamar dan okupansi dihitung otomatis","Catat pembayaran dalam beberapa ketukan","Laporan kas append-only dan deposit terpantau"],"tampil_tombol_daftar_pemilik":true,"tampil_tombol_aktivasi_penghuni":true}'::jsonb,
    updated_at = now()
where kunci = 'halaman_awal'
  and diubah_oleh is null;

-- +goose Down
update pengaturan_platform
set nilai = '{"judul":"Kelola operasional kos lebih tertib","subjudul":"Pantau kamar, kontrak, tagihan, pembayaran cepat, dan laporan kas dalam satu workspace.","daftar_keunggulan":["Status kamar dan okupansi dihitung otomatis","Catat pembayaran dalam beberapa ketukan","Laporan kas append-only dan deposit terpantau"],"tampil_tombol_daftar_pemilik":true,"tampil_tombol_aktivasi_penghuni":true}'::jsonb,
    updated_at = now()
where kunci = 'halaman_awal'
  and diubah_oleh is null;
