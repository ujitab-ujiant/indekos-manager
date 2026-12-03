package identitas

import (
	"testing"
	"time"
)

func TestValidasiEmailDanPassword(t *testing.T) {
	got, err := ValidasiEmail(" Pengelola@Contoh.ID ")
	if err != nil || got != "pengelola@contoh.id" {
		t.Fatalf("ValidasiEmail = (%q, %v), ingin pengelola@contoh.id", got, err)
	}
	for _, bad := range []string{"", "tanpa-at", "a@localhost", "Nama <a@b.id>"} {
		if _, err := ValidasiEmail(bad); err == nil {
			t.Errorf("ValidasiEmail(%q) seharusnya gagal", bad)
		}
	}
	if err := ValidasiPassword("1234567"); err == nil {
		t.Fatal("password 7 karakter seharusnya gagal")
	}
	if err := ValidasiPassword("SandiKuat8"); err != nil {
		t.Fatalf("password valid gagal: %v", err)
	}
}

func TestApakahTerkunciDanWajib2FA(t *testing.T) {
	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	nanti := now.Add(10 * time.Minute)
	lewat := now.Add(-1 * time.Minute)

	if ApakahTerkunci(nil, now) {
		t.Fatal("nil tidak boleh terkunci")
	}
	if !ApakahTerkunci(&nanti, now) {
		t.Fatal("masa depan seharusnya terkunci")
	}
	if ApakahTerkunci(&lewat, now) {
		t.Fatal("masa lalu tidak boleh terkunci")
	}

	if !Wajib2FA(PeranDevAdmin, false) || !Wajib2FA("", true) || Wajib2FA("", false) {
		t.Fatal("evaluasi Wajib2FA tidak sesuai aturan")
	}
}

func TestHitungStatusUndangan(t *testing.T) {
	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	t1 := now.Add(-1 * time.Hour)
	besok := now.Add(24 * time.Hour)
	kemarin := now.Add(-24 * time.Hour)

	cases := []struct {
		nama   string
		terima *time.Time
		cabut  *time.Time
		exp    time.Time
		want   string
	}{
		{"aktif", nil, nil, besok, "menunggu"},
		{"diterima", &t1, nil, besok, "diterima"},
		{"dicabut", nil, &t1, besok, "dicabut"},
		{"kedaluwarsa", nil, nil, kemarin, "kedaluwarsa"},
	}
	for _, tc := range cases {
		if got := HitungStatusUndangan(tc.terima, tc.cabut, tc.exp, now); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.nama, got, tc.want)
		}
	}
}
