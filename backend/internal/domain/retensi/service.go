package retensi

import (
	"context"
	"errors"
	"time"

	"indekos/backend/internal/audit"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	db      *store.DB
	storage storage.Penyimpanan
}

func NewService(db *store.DB, storeMedia storage.Penyimpanan) *Service {
	return &Service{db: db, storage: storeMedia}
}

// JalankanPembersihan menghapus berkas fisik yang melewati masa retensi, menandai timestamp
// pembersihan di database secara idempoten, dan mencatat ringkasannya ke audit log platform.
func (s *Service) JalankanPembersihan(ctx context.Context, sekarang time.Time) (int, error) {
	dibersihkan := 0
	err := s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		kebijakanRows, err := q.DaftarKebijakanRetensi(ctx)
		if err != nil {
			return err
		}
		aturan := make([]AturanKebijakan, 0, len(kebijakanRows))
		for _, k := range kebijakanRows {
			aturan = append(aturan, AturanKebijakan{
				Jenis:          k.Jenis,
				MasaSimpanHari: k.MasaSimpanHari,
				Aktif:          k.Aktif,
			})
		}
		batas := HitungBatasWaktu(aturan, sekarang)

		target, err := q.DaftarPengajuanSiapRetensi(ctx, store.DaftarPengajuanSiapRetensiParams{
			DiputuskanAt:   pgtype.Timestamptz{Time: batas.CutoffDisetujui, Valid: true},
			DiputuskanAt_2: pgtype.Timestamptz{Time: batas.CutoffDitolak, Valid: true},
			UpdatedAt:      pgtype.Timestamptz{Time: batas.CutoffDraf, Valid: true},
			Limit:          100,
		})
		if err != nil {
			return err
		}

		for _, p := range target {
			docs, err := q.DaftarDokumenPengajuanAdmin(ctx, p.ID)
			if err != nil {
				return err
			}
			for _, d := range docs {
				if s.storage != nil {
					if delErr := s.storage.Hapus(ctx, d.Path); delErr != nil && !errors.Is(delErr, storage.ErrTidakDitemukan) {
						return delErr
					}
				}
				if err := q.TandaiDokumenDihapusRetensi(ctx, d.ID); err != nil {
					return err
				}
			}
			if err := q.TandaiPengajuanDibersihkan(ctx, p.ID); err != nil {
				return err
			}
			if _, err := audit.CatatPlatformTx(ctx, q, audit.Entri{
				Aksi:      "retensi.berkas_dibersihkan",
				ObjekTipe: "pengajuan_owner",
				ObjekID:   tenant.FormatUUID(p.ID),
				Sesudah:   map[string]any{"jumlah_dokumen": len(docs)},
			}); err != nil {
				return err
			}
			dibersihkan++
		}
		return nil
	})
	return dibersihkan, err
}
