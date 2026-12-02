package entitlement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"indekos/backend/internal/store"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Service membaca status platform dan workspace dari PostgreSQL lalu mengevaluasinya.
type Service struct {
	db  *store.DB
	now func() time.Time
}

// NewService membuat Service entitlement.
func NewService(db *store.DB) *Service {
	return &Service{
		db:  db,
		now: time.Now,
	}
}

// Cek memastikan workspace boleh mengakses fiturKunci.
func (s *Service) Cek(ctx context.Context, workspaceID pgtype.UUID, fiturKunci string) error {
	snap, err := s.muatSnapshot(ctx, workspaceID)
	if err != nil {
		return err
	}
	return EvaluasiFitur(s.now(), snap, fiturKunci)
}

// CekBatas memastikan penambahan satu entitas pada fiturKunci tidak melebihi batas paket.
func (s *Service) CekBatas(ctx context.Context, workspaceID pgtype.UUID, fiturKunci, kunciBatas string, jumlahSaatIni int64) error {
	snap, err := s.muatSnapshot(ctx, workspaceID)
	if err != nil {
		return err
	}
	return EvaluasiBatas(s.now(), snap, fiturKunci, kunciBatas, jumlahSaatIni)
}

func (s *Service) muatSnapshot(ctx context.Context, workspaceID pgtype.UUID) (SnapshotWorkspace, error) {
	snap := SnapshotWorkspace{
		PlanMode:   ModeGratisPenuh,
		PaketKunci: "gratis",
		FiturPaket: make(map[string]FiturPaket),
		Overrides:  make(map[string]Override),
	}

	err := s.db.WithWorkspaceTx(ctx, workspaceID, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		if rawMode, err := q.AmbilPengaturanPlatform(ctx, "plan_mode"); err == nil {
			var mode string
			if err := json.Unmarshal(rawMode, &mode); err == nil && mode != "" {
				snap.PlanMode = mode
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("ambil plan_mode: %w", err)
		}

		if rawSampai, err := q.AmbilPengaturanPlatform(ctx, "gratis_sampai"); err == nil {
			var ts *time.Time
			if err := json.Unmarshal(rawSampai, &ts); err == nil {
				snap.GratisSampai = ts
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("ambil gratis_sampai: %w", err)
		}

		if lang, err := q.AmbilLanggananAktifWorkspace(ctx); err == nil {
			snap.PaketKunci = lang.PaketKunci
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("ambil langganan: %w", err)
		}

		fiturRows, err := q.AmbilFiturPaket(ctx, snap.PaketKunci)
		if err != nil {
			return fmt.Errorf("ambil fitur paket: %w", err)
		}
		for _, r := range fiturRows {
			batas := make(map[string]int64)
			if len(r.Batas) > 0 {
				if err := json.Unmarshal(r.Batas, &batas); err != nil {
					return fmt.Errorf("parse batas fitur %s: %w", r.FiturKunci, err)
				}
			}
			snap.FiturPaket[r.FiturKunci] = FiturPaket{Batas: batas}
		}

		overrides, err := q.AmbilOverrideAktifWorkspace(ctx)
		if err != nil {
			return fmt.Errorf("ambil override: %w", err)
		}
		for _, ov := range overrides {
			var sampai *time.Time
			if ov.Sampai.Valid {
				t := ov.Sampai.Time
				sampai = &t
			}
			snap.Overrides[ov.FiturKunci] = Override{Sampai: sampai}
		}
		return nil
	})
	return snap, err
}
