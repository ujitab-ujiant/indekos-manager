package onboarding

import "testing"

func TestValidasiNomorKTPDanBerkas(t *testing.T) {
	if err := ValidasiNomorKTP("3201010101900001"); err != nil {
		t.Fatalf("KTP valid seharusnya lulus: %v", err)
	}
	for _, bad := range []string{"123", "320101010190000a", "32010101019000011"} {
		if err := ValidasiNomorKTP(bad); err == nil {
			t.Errorf("KTP %q seharusnya ditolak", bad)
		}
	}

	aturan := AturanDefault()
	if ext, err := ValidasiBerkas(DokKTP, "image/jpeg", 1024, aturan); err != nil || ext != ".jpg" {
		t.Fatalf("JPEG valid ditolak: ext=%q err=%v", ext, err)
	}
	if _, err := ValidasiBerkas(DokKTP, "text/html; charset=utf-8", 1024, aturan); err == nil {
		t.Fatal("MIME text/html seharusnya ditolak")
	}
	if _, err := ValidasiBerkas(DokKTP, "image/png", 6*1024*1024, aturan); err == nil {
		t.Fatal("berkas > 5MB seharusnya ditolak")
	}
}

func TestValidasiSiapKirim(t *testing.T) {
	aturan := AturanDefault()
	lengkap := Pengajuan{
		Status:         StatusDraf,
		NamaKTP:        "Budi Santoso",
		AlamatDomisili: "Jl. Contoh No. 1",
		NomorWA:        "+6281234567890",
		KTPTerisi:      true,
		NamaProperti:   "Kos Melati",
		AlamatProperti: "Jl. Melati No. 2",
		PerkiraanKamar: 10,
	}
	docsLengkap := []Dokumen{
		{Jenis: DokPasFoto},
		{Jenis: DokKTP},
		{Jenis: DokFotoDepan},
		{Jenis: DokBuktiKepemilikan},
	}

	if err := ValidasiSiapKirim(lengkap, docsLengkap, aturan); err != nil {
		t.Fatalf("pengajuan lengkap seharusnya siap kirim: %v", err)
	}
	if err := ValidasiSiapKirim(lengkap, docsLengkap[:3], aturan); err == nil {
		t.Fatal("pengajuan tanpa bukti kepemilikan seharusnya ditolak")
	}
	tidakBisa := lengkap
	tidakBisa.Status = StatusMenungguReview
	if err := ValidasiSiapKirim(tidakBisa, docsLengkap, aturan); err == nil {
		t.Fatal("status menunggu_review tidak boleh dikirim ulang")
	}
}
