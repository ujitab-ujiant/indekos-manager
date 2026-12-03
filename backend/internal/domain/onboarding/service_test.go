package onboarding_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/domain/onboarding"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func buatAkunTerverifikasi(t *testing.T, idSvc *identitas.Service, prefix string) pgtype.UUID {
	t.Helper()
	ctx := context.Background()
	email := prefix + "-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"
	tok, err := idSvc.Daftar(ctx, identitas.InputDaftar{
		Nama:     "Pemohon " + prefix,
		Email:    email,
		Password: "PasswordUji#1",
	})
	if err != nil {
		t.Fatalf("Daftar %s: %v", prefix, err)
	}
	if err := idSvc.VerifikasiEmail(ctx, tok); err != nil {
		t.Fatalf("VerifikasiEmail %s: %v", prefix, err)
	}
	res, err := idSvc.Masuk(ctx, identitas.InputMasuk{Pengenal: email, Password: "PasswordUji#1"})
	if err != nil || res.Sesi == nil {
		t.Fatalf("Masuk %s: %v", prefix, err)
	}
	return res.Sesi.Akun.ID
}

// Header PNG valid minimal agar http.DetectContentType mendeteksi image/png.
func dummyPNG() []byte {
	return append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 32)...)
}

func TestOnboardingValidasiBerkasDanSatuKTPSatuWorkspace(t *testing.T) {
	db := testdb.Siapkan(t)
	ctx := context.Background()
	sandi, _ := auth.NewSandiKolom(strings.Repeat("34", 32), strings.Repeat("hmac-onboard-uji-", 3))
	toks, _ := auth.NewPembuatToken(strings.Repeat("jwt-onboard-uji-", 3), "indekos-test")
	storeMedia, err := storage.NewLokal(t.TempDir(), "http://localhost:8080", strings.Repeat("sign-secret-", 3))
	if err != nil {
		t.Fatalf("NewLokal: %v", err)
	}

	idSvc := identitas.NewService(db, nil, toks, sandi, "http://localhost:8080", "Indekos")
	onSvc := onboarding.NewService(db, storeMedia, sandi)

	akun1 := buatAkunTerverifikasi(t, idSvc, "onb1")
	akun2 := buatAkunTerverifikasi(t, idSvc, "onb2")
	t.Cleanup(func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			_, _ = tx.Exec(ctx, "delete from pengajuan_owner where akun_id = any($1)", []pgtype.UUID{akun1, akun2})
			_, _ = tx.Exec(ctx, "delete from akun where id = any($1)", []pgtype.UUID{akun1, akun2})
			return nil
		})
	})

	// MIME tidak diizinkan dan ukuran > 5MB wajib ditolak.
	if _, err := onSvc.UnggahDokumen(ctx, akun1, onboarding.DokKTP, []byte("<html>bukan gambar</html>")); err == nil {
		t.Fatal("file HTML seharusnya ditolak")
	}
	terlaluBesar := make([]byte, 5*1024*1024+10)
	copy(terlaluBesar, dummyPNG())
	if _, err := onSvc.UnggahDokumen(ctx, akun1, onboarding.DokKTP, terlaluBesar); err == nil {
		t.Fatal("file > 5MB seharusnya ditolak")
	}

	ktpSama := fmt.Sprintf("3202%012d", time.Now().UnixNano()%1_000_000_000_000)
	for _, jenis := range []string{onboarding.DokPasFoto, onboarding.DokKTP, onboarding.DokFotoDepan, onboarding.DokBuktiKepemilikan} {
		if _, err := onSvc.UnggahDokumen(ctx, akun1, jenis, dummyPNG()); err != nil {
			t.Fatalf("unggah %s gagal: %v", jenis, err)
		}
	}
	if _, err := onSvc.SimpanDraf(ctx, onboarding.InputSimpanDraf{
		AkunID:         akun1,
		NamaKTP:        "Pemilik Satu",
		JenisPemilik:   "perorangan",
		AlamatDomisili: "Jl. Mawar No. 1",
		NomorWA:        "081234560001",
		NomorKTP:       ktpSama,
		NamaProperti:   "Kos Mawar",
		AlamatProperti: "Jl. Mawar No. 2",
		PerkiraanKamar: 12,
	}); err != nil {
		t.Fatalf("SimpanDraf akun1: %v", err)
	}
	sent, err := onSvc.KirimPengajuan(ctx, akun1)
	if err != nil || sent.Status != onboarding.StatusMenungguReview {
		t.Fatalf("KirimPengajuan akun1 gagal: status=%q err=%v", sent.Status, err)
	}

	// Akun kedua mencoba mengirim dengan nomor KTP yang sama -> harus ditolak (1 KTP 1 workspace).
	for _, jenis := range []string{onboarding.DokPasFoto, onboarding.DokKTP, onboarding.DokFotoDepan, onboarding.DokBuktiKepemilikan} {
		if _, err := onSvc.UnggahDokumen(ctx, akun2, jenis, dummyPNG()); err != nil {
			t.Fatalf("unggah akun2 %s: %v", jenis, err)
		}
	}
	if _, err := onSvc.SimpanDraf(ctx, onboarding.InputSimpanDraf{
		AkunID:         akun2,
		NamaKTP:        "Pemilik Dua",
		JenisPemilik:   "perorangan",
		AlamatDomisili: "Jl. Melati No. 1",
		NomorWA:        "081234560002",
		NomorKTP:       ktpSama,
		NamaProperti:   "Kos Melati",
		AlamatProperti: "Jl. Melati No. 2",
		PerkiraanKamar: 8,
	}); err != nil {
		t.Fatalf("SimpanDraf akun2: %v", err)
	}
	if _, err := onSvc.KirimPengajuan(ctx, akun2); err == nil || !strings.Contains(err.Error(), "ktp_sudah_terdaftar") {
		t.Fatalf("seharusnya menolak KTP duplikat, dapat: %v", err)
	}
}
