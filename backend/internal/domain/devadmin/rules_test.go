package devadmin

import "testing"

func TestValidasiKeputusanDanHakPeran(t *testing.T) {
	if !BolehUbahPengaturan("dev_admin") || BolehUbahPengaturan("dev_verifier") || BolehUbahPengaturan("dev_support") {
		t.Fatal("hanya dev_admin yang boleh mengubah pengaturan platform")
	}
	if !BolehTinjauDev("dev_verifier") || BolehTinjauDev("dev_support") {
		t.Fatal("dev_support seharusnya hanya baca")
	}

	if st, err := ValidasiKeputusan("menunggu_review", KeputusanSetujui, nil, ""); err != nil || st != "disetujui" {
		t.Fatalf("setujui gagal: st=%q err=%v", st, err)
	}
	if _, err := ValidasiKeputusan("draf", KeputusanSetujui, nil, ""); err == nil {
		t.Fatal("status draf tidak boleh langsung disetujui")
	}
	if _, err := ValidasiKeputusan("sedang_ditinjau", KeputusanMintaRevisi, nil, "foto buram"); err == nil {
		t.Fatal("minta_revisi tanpa item_revisi harus ditolak")
	}
	if _, err := ValidasiKeputusan("sedang_ditinjau", KeputusanTolak, nil, " "); err == nil {
		t.Fatal("tolak tanpa alasan harus ditolak")
	}
	if err := ValidasiPengaturan("branding", map[string]any{"nama": "KosBeres", "slogan": "Rapi", "logo_url": "/brand/logo.png"}); err != nil {
		t.Fatalf("branding valid ditolak: %v", err)
	}
	if err := ValidasiPengaturan("kunci_asing", map[string]any{"x": 1}); err == nil {
		t.Fatal("kunci pengaturan tak dikenal harus ditolak")
	}
}
