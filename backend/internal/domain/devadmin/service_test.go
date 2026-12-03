package devadmin_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/domain/devadmin"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/domain/onboarding"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func dummyPNG() []byte {
	return append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 24)...)
}

func TestDevAdminACCWorkspaceEmailAtomikDanBrandingConfig(t *testing.T) {
	db := testdb.Siapkan(t)
	ctx := context.Background()
	workers := jobs.DaftarWorker(nil, nil, nil, nil)
	riverClient, err := jobs.NewClient(db.AppPool, workers, nil, false)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	sandi, _ := auth.NewSandiKolom(strings.Repeat("56", 32), strings.Repeat("hmac-devadmin-uji-", 3))
	toks, _ := auth.NewPembuatToken(strings.Repeat("jwt-devadmin-uji-", 3), "indekos-test")
	storeMedia, _ := storage.NewLokal(t.TempDir(), "http://localhost:8080", strings.Repeat("sign-devadmin-", 3))

	idSvc := identitas.NewService(db, riverClient, toks, sandi, "http://localhost:8080", "Indekos")
	onSvc := onboarding.NewService(db, storeMedia, sandi)
	devSvc := devadmin.NewService(db, riverClient, storeMedia, "Indekos", "/brand/logo-mark.png")

	// Siapkan akun pemohon terverifikasi dan kirim pengajuan.
	emailPemohon := "calon-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"
	tokVerif, _ := idSvc.Daftar(ctx, identitas.InputDaftar{Nama: "Rani Pemilik", Email: emailPemohon, Password: "PasswordOwner#1"})
	_ = idSvc.VerifikasiEmail(ctx, tokVerif)
	loginRes, _ := idSvc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailPemohon, Password: "PasswordOwner#1"})
	akunPemohon := loginRes.Sesi.Akun.ID

	// Siapkan dev_admin.
	emailDev := "reviewer-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"
	devID, _, err := idSvc.BuatDevAdminCLI(ctx, emailDev, "Admin Platform", identitas.PeranDevAdmin)
	if err != nil {
		t.Fatalf("BuatDevAdminCLI: %v", err)
	}

	var createdWSID pgtype.UUID
	t.Cleanup(func() {
		if cErr := db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, `update pengaturan_platform set nilai = '{"nama":"","slogan":"Manajemen kos terpadu dari kamar hingga laporan kas","logo_url":""}'::jsonb, diubah_oleh = null where kunci = 'branding'`); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "delete from river_job where kind = 'kirim_email' and args->>'kepada' = $1", emailPemohon); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "delete from pengajuan_owner where akun_id = $1", akunPemohon); err != nil {
				return err
			}
			if createdWSID.Valid {
				if _, err := tx.Exec(ctx, "delete from audit_log where workspace_id = $1 or akun_id = $2", createdWSID, devID); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, "delete from keanggotaan_workspace where workspace_id = $1", createdWSID); err != nil {
					return err
				}
				if _, err := tx.Exec(ctx, "delete from workspace where id = $1", createdWSID); err != nil {
					return err
				}
			}
			if _, err := tx.Exec(ctx, "delete from audit_log where akun_id = $1", devID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, "delete from akun where id = any($1)", []pgtype.UUID{akunPemohon, devID}); err != nil {
				return err
			}
			return nil
		}); cErr != nil {
			t.Errorf("cleanup devadmin gagal: %v", cErr)
		}
	})

	ktpFiktif := fmt.Sprintf("3201%012d", time.Now().UnixNano()%1_000_000_000_000)
	for _, j := range []string{onboarding.DokPasFoto, onboarding.DokKTP, onboarding.DokFotoDepan, onboarding.DokBuktiKepemilikan} {
		_, _ = onSvc.UnggahDokumen(ctx, akunPemohon, j, dummyPNG())
	}
	_, _ = onSvc.SimpanDraf(ctx, onboarding.InputSimpanDraf{
		AkunID: akunPemohon, NamaKTP: "Rani", JenisPemilik: "perorangan",
		AlamatDomisili: "Jl. Kenanga 1", NomorWA: "081300001122", NomorKTP: ktpFiktif,
		NamaProperti: "Kos Kenanga", AlamatProperti: "Jl. Kenanga 2", PerkiraanKamar: 16,
	})
	pengajuan, err := onSvc.KirimPengajuan(ctx, akunPemohon)
	if err != nil {
		t.Fatalf("KirimPengajuan: %v", err)
	}

	// dev_support tidak boleh memutuskan pengajuan.
	if _, err := devSvc.PutuskanPengajuan(ctx, devadmin.InputKeputusan{
		PengajuanID: pengajuan.ID, ActorID: devID, ActorPeran: identitas.PeranDevSupport,
		Keputusan: devadmin.KeputusanSetujui,
	}); err == nil {
		t.Fatal("dev_support tidak boleh menyetujui pengajuan")
	}

	// ACC pengajuan -> membuat workspace aktif + owner terkunci + email keputusan + audit log.
	if err := devSvc.MulaiTinjau(ctx, devID, identitas.PeranDevAdmin, pengajuan.ID, "req-1"); err != nil {
		t.Fatalf("MulaiTinjau: %v", err)
	}
	hasil, err := devSvc.PutuskanPengajuan(ctx, devadmin.InputKeputusan{
		PengajuanID: pengajuan.ID,
		ActorID:     devID,
		ActorPeran:  identitas.PeranDevAdmin,
		Keputusan:   devadmin.KeputusanSetujui,
		RequestID:   "req-acc",
	})
	if err != nil || hasil.Status != "disetujui" || !hasil.WorkspaceID.Valid {
		t.Fatalf("PutuskanPengajuan ACC gagal: %+v err=%v", hasil, err)
	}
	createdWSID = hasil.WorkspaceID

	// Cek keanggotaan owner sudah aktif di profil pemohon.
	profil, err := idSvc.AmbilProfilSaya(ctx, akunPemohon)
	if err != nil || len(profil.Keanggotaan) != 1 || profil.Keanggotaan[0].PeranSistem != "owner" {
		t.Fatalf("keanggotaan owner tidak terbentuk: %+v err=%v", profil, err)
	}

	// Keputusan ulang pada pengajuan yang sudah disetujui ditolak.
	if _, err := devSvc.PutuskanPengajuan(ctx, devadmin.InputKeputusan{
		PengajuanID: pengajuan.ID, ActorID: devID, ActorPeran: identitas.PeranDevAdmin,
		Keputusan: devadmin.KeputusanTolak, Alasan: "terlambat",
	}); err == nil {
		t.Fatal("transisi pengajuan disetujui -> ditolak seharusnya gagal")
	}

	// Email keputusan masuk ke river_job dalam transaksi ACC yang sama.
	var jmlEmail int
	if err := db.WithAdminTx(ctx, func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			"select count(*) from river_job where kind = 'kirim_email' and args->>'kepada' = $1 and args->>'subjek' like '%Disetujui%'",
			emailPemohon,
		).Scan(&jmlEmail)
	}); err != nil || jmlEmail != 1 {
		t.Fatalf("job email keputusan ACC tidak ditemukan di river_job: jml=%d err=%v", jmlEmail, err)
	}

	// Pengaturan branding via Dev Admin memengaruhi AmbilKonfigurasiPublik.
	if _, err := devSvc.UbahPengaturan(ctx, devID, identitas.PeranDevAdmin, "branding", map[string]any{
		"nama":     "KosBeres Pro",
		"slogan":   "Kelola kos tanpa ribet",
		"logo_url": "/brand/logo-custom.png",
	}, "req-brand"); err != nil {
		t.Fatalf("UbahPengaturan branding gagal: %v", err)
	}
	pub, err := devSvc.AmbilKonfigurasiPublik(ctx)
	if err != nil || pub.Branding.Nama != "KosBeres Pro" || pub.Branding.LogoURL != "/brand/logo-custom.png" {
		t.Fatalf("AmbilKonfigurasiPublik tidak membaca pengaturan baru: %+v err=%v", pub, err)
	}
}
