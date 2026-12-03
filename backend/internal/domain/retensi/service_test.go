package retensi_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"indekos/backend/internal/domain/retensi"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestRetensiBerkasIdempoten(t *testing.T) {
	db := testdb.Siapkan(t)
	ctx := context.Background()
	storeMedia, err := storage.NewLokal(t.TempDir(), "http://localhost:8080", strings.Repeat("retensi-sign-", 3))
	if err != nil {
		t.Fatalf("NewLokal: %v", err)
	}
	svc := retensi.NewService(db, storeMedia)

	akunID := tenant.NewUUID()
	pengajuanID := tenant.NewUUID()
	kunciFile := "onboarding/retensi-uji/" + tenant.FormatUUID(tenant.NewUUID()) + ".png"
	if _, err := storeMedia.Simpan(ctx, kunciFile, bytes.NewReader([]byte("dummy-berkas"))); err != nil {
		t.Fatalf("Simpan file uji: %v", err)
	}

	diputuskanLalu := time.Now().UTC().Add(-45 * 24 * time.Hour)
	err = db.WithAdminTx(ctx, func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "insert into akun (id, nama, email) values ($1, 'Uji Retensi', $2::text::citext)",
			akunID, "retensi-"+tenant.FormatUUID(akunID)[:8]+"@example.invalid"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into pengajuan_owner (id, akun_id, status, diputuskan_at)
			values ($1, $2, 'disetujui', $3)`, pengajuanID, akunID, diputuskanLalu); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `insert into pengajuan_dokumen (pengajuan_id, jenis, path, mime, ukuran, sha256)
			values ($1, 'ktp', $2, 'image/png', 12, 'deadbeef')`, pengajuanID, kunciFile)
		return err
	})
	if err != nil {
		t.Fatalf("seed retensi: %v", err)
	}
	t.Cleanup(func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			_, _ = tx.Exec(ctx, "delete from audit_log where objek_id = $1", tenant.FormatUUID(pengajuanID))
			_, _ = tx.Exec(ctx, "delete from pengajuan_owner where id = $1", pengajuanID)
			_, _ = tx.Exec(ctx, "delete from akun where id = $1", akunID)
			return nil
		})
	})

	// Eksekusi pertama menghapus file fisik dan menandai dibersihkan.
	n1, err := svc.JalankanPembersihan(ctx, time.Now().UTC())
	if err != nil || n1 < 1 {
		t.Fatalf("JalankanPembersihan pertama gagal: n=%d err=%v", n1, err)
	}
	if _, openErr := storeMedia.Buka(ctx, kunciFile); !errors.Is(openErr, storage.ErrTidakDitemukan) {
		t.Fatalf("file fisik seharusnya sudah terhapus, dapat: %v", openErr)
	}

	// Eksekusi kedua harus idempoten (tidak memproses ulang pengajuan yang sama).
	n2, err := svc.JalankanPembersihan(ctx, time.Now().UTC())
	if err != nil || n2 != 0 {
		t.Fatalf("JalankanPembersihan kedua seharusnya idempoten (0), dapat: n=%d err=%v", n2, err)
	}
	_ = pgtype.UUID{}
}
