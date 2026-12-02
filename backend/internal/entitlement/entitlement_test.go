package entitlement

import (
	"context"
	"errors"
	"testing"
	"time"

	"indekos/backend/internal/store"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
)

func TestEvaluasiFiturDanBatas(t *testing.T) {
	sekarang := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	besok := sekarang.Add(24 * time.Hour)
	kemarin := sekarang.Add(-24 * time.Hour)

	snapGratisPenuh := SnapshotWorkspace{
		PlanMode:   ModeGratisPenuh,
		PaketKunci: "gratis",
	}
	snapGratisKedaluwarsa := SnapshotWorkspace{
		PlanMode:     ModeGratisPenuh,
		GratisSampai: &kemarin,
		PaketKunci:   "gratis",
		FiturPaket: map[string]FiturPaket{
			"properti_kamar": {Batas: map[string]int64{"properti": 2, "kamar": 30}},
		},
	}
	snapBerbayarPaketGratis := SnapshotWorkspace{
		PlanMode:   ModeBerbayar,
		PaketKunci: "gratis",
		FiturPaket: map[string]FiturPaket{
			"properti_kamar": {Batas: map[string]int64{"properti": 2, "kamar": 30}},
		},
		Overrides: map[string]Override{
			"laundry":          {Sampai: &besok},
			"dokumen_template": {Sampai: &kemarin},
		},
	}

	kasus := []struct {
		nama       string
		snap       SnapshotWorkspace
		fitur      string
		kunciBatas string
		jumlah     int64
		wantKode   string
	}{
		{
			nama:  "mode gratis_penuh membuka fitur berbayar",
			snap:  snapGratisPenuh,
			fitur: "laundry",
		},
		{
			nama:     "mode gratis_penuh dengan gratis_sampai lewat memblokir fitur berbayar",
			snap:     snapGratisKedaluwarsa,
			fitur:    "laundry",
			wantKode: KodeFiturBerbayar,
		},
		{
			nama:  "mode berbayar dengan override aktif mengizinkan fitur",
			snap:  snapBerbayarPaketGratis,
			fitur: "laundry",
		},
		{
			nama:     "mode berbayar dengan override kedaluwarsa menolak fitur",
			snap:     snapBerbayarPaketGratis,
			fitur:    "dokumen_template",
			wantKode: KodeFiturBerbayar,
		},
		{
			nama:       "batas properti di bawah maksimal diizinkan",
			snap:       snapBerbayarPaketGratis,
			fitur:      "properti_kamar",
			kunciBatas: "properti",
			jumlah:     1,
		},
		{
			nama:       "batas properti mencapai maksimal ditolak 402 batas_paket",
			snap:       snapBerbayarPaketGratis,
			fitur:      "properti_kamar",
			kunciBatas: "properti",
			jumlah:     2,
			wantKode:   KodeBatasPaket,
		},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			var err error
			if tc.kunciBatas != "" {
				err = EvaluasiBatas(sekarang, tc.snap, tc.fitur, tc.kunciBatas, tc.jumlah)
			} else {
				err = EvaluasiFitur(sekarang, tc.snap, tc.fitur)
			}
			if tc.wantKode == "" {
				if err != nil {
					t.Fatalf("tidak mengharapkan galat, dapat: %v", err)
				}
				return
			}
			var entErr *Error
			if !errors.As(err, &entErr) {
				t.Fatalf("ingin *entitlement.Error, dapat: %v", err)
			}
			if entErr.Kode != tc.wantKode {
				t.Fatalf("kode=%q, ingin %q", entErr.Kode, tc.wantKode)
			}
		})
	}
}

func TestServiceDBEntitlementDanRLS(t *testing.T) {
	db := testdb.Siapkan(t)
	wsA, wsB := testdb.BuatDuaWorkspace(t, db)
	svc := NewService(db)
	ctx := context.Background()

	// Bawaan dari migrasi 00006 adalah gratis_penuh: fitur berbayar terbuka.
	if err := svc.Cek(ctx, wsA, "laundry"); err != nil {
		t.Fatalf("mode bawaan gratis_penuh harus membuka laundry: %v", err)
	}

	// Ubah sementara plan_mode ke berbayar dan beri override hanya untuk wsA.
	t.Cleanup(func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "update pengaturan_platform set nilai = '\"gratis_penuh\"'::jsonb where kunci = 'plan_mode'")
			return err
		})
	})

	err := db.WithAdminTx(ctx, func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "update pengaturan_platform set nilai = '\"berbayar\"'::jsonb where kunci = 'plan_mode'"); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			"insert into entitlement_override (workspace_id, fitur_kunci) values ($1, 'laundry')",
			wsA,
		)
		return err
	})
	if err != nil {
		t.Fatalf("setup mode berbayar: %v", err)
	}

	if err := svc.Cek(ctx, wsA, "laundry"); err != nil {
		t.Fatalf("wsA punya override laundry harus lolos: %v", err)
	}
	errB := svc.Cek(ctx, wsB, "laundry")
	var entErr *Error
	if !errors.As(errB, &entErr) || entErr.Kode != KodeFiturBerbayar {
		t.Fatalf("wsB tanpa override harus ditolak fitur_berbayar, dapat: %v", errB)
	}
}
