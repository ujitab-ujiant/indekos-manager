package contoh

import (
	"context"
	"fmt"

	"indekos/backend/internal/audit"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

// Service mengorkestrasi transaksi workspace, audit log, dan enqueue job River.
type Service struct {
	db    *store.DB
	river *river.Client[pgx.Tx]
}

// NewService membuat Service contoh.
func NewService(db *store.DB, riverClient *river.Client[pgx.Tx]) *Service {
	return &Service{db: db, river: riverClient}
}

// BuatPropertiDenganJob menyimpan properti contoh, mencatat audit, dan memasukkan
// job River dalam SATU transaksi database. Jika setelahEnqueue mengembalikan error
// (dipakai tes rollback), seluruh perubahan termasuk job otomatis dibatalkan.
func (s *Service) BuatPropertiDenganJob(
	ctx context.Context,
	in InputBuatProperti,
	setelahEnqueue func() error,
) (store.Properti, error) {
	nama, slug, err := ValidasiBuatProperti(in)
	if err != nil {
		return store.Properti{}, err
	}

	var hasil store.Properti
	err = s.db.WithWorkspaceTx(ctx, in.WorkspaceID, func(ctx context.Context, q *store.Queries, tx pgx.Tx) error {
		prop, err := q.BuatPropertiContoh(ctx, store.BuatPropertiContohParams{
			WorkspaceID: in.WorkspaceID,
			Nama:        nama,
			Slug:        slug,
		})
		if err != nil {
			return fmt.Errorf("simpan properti contoh: %w", err)
		}

		if _, err := audit.CatatTx(ctx, q, audit.Entri{
			WorkspaceID: in.WorkspaceID,
			Aksi:        "contoh.properti_dibuat",
			ObjekTipe:   "properti",
			ObjekID:     tenant.FormatUUID(prop.ID),
			Sesudah:     map[string]string{"slug": prop.Slug},
			RequestID:   in.RequestID,
		}); err != nil {
			return fmt.Errorf("catat audit contoh: %w", err)
		}

		if s.river != nil {
			if _, err := s.river.InsertTx(ctx, tx, jobs.ContohAuditArgs{
				WorkspaceID: tenant.FormatUUID(in.WorkspaceID),
				Pesan:       "properti dibuat: " + prop.Slug,
			}, nil); err != nil {
				return fmt.Errorf("enqueue job contoh: %w", err)
			}
		}

		if setelahEnqueue != nil {
			if err := setelahEnqueue(); err != nil {
				return err
			}
		}
		hasil = prop
		return nil
	})
	if err != nil {
		return store.Properti{}, err
	}
	return hasil, nil
}
