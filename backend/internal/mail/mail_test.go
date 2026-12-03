package mail

import (
	"context"
	"testing"
)

func TestRecorderDanBersihkanBaris(t *testing.T) {
	rec := &Recorder{}
	err := rec.Kirim(context.Background(), Pesan{
		Kepada:    "uji@example.invalid",
		Subjek:    "Verifikasi Email",
		TeksPolos: "Halo!",
	})
	if err != nil {
		t.Fatalf("Kirim gagal: %v", err)
	}
	semua := rec.Semua()
	if len(semua) != 1 || semua[0].Kepada != "uji@example.invalid" {
		t.Fatalf("pesan terekam tidak sesuai: %+v", semua)
	}

	bersih := bersihkanBaris("a@b.id\r\nBcc: evil@x.id\n")
	if bersih != "a@b.idBcc: evil@x.id" {
		t.Fatalf("header injection tidak dibersihkan: %q", bersih)
	}
}
