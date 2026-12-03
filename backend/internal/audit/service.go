// Package audit mencatat aksi sensitif dan perubahan penting ke tabel audit_log.
package audit

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"

	"indekos/backend/internal/store"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Entri mendeskripsikan satu baris catatan audit. Sebelum/Sesudah tidak boleh
// memuat password, token, atau nomor KTP polos.
type Entri struct {
	WorkspaceID pgtype.UUID
	AkunID      pgtype.UUID
	Aksi        string
	ObjekTipe   string
	ObjekID     string
	Sebelum     any
	Sesudah     any
	IP          *netip.Addr
	RequestID   string
}

// CatatTx menulis audit log di dalam transaksi domain yang sudah aktif sehingga
// audit selalu batal bersama transaksi bila terjadi rollback.
func CatatTx(ctx context.Context, q *store.Queries, e Entri) (pgtype.UUID, error) {
	if !e.WorkspaceID.Valid {
		return pgtype.UUID{}, errors.New("workspace_id audit wajib valid")
	}
	return catatTx(ctx, q, e)
}

// CatatPlatformTx menulis audit log tingkat platform (workspace_id opsional/null)
// dari dalam transaksi AdminPool (misalnya konsol Dev Admin atau job retensi).
func CatatPlatformTx(ctx context.Context, q *store.Queries, e Entri) (pgtype.UUID, error) {
	return catatTx(ctx, q, e)
}

func catatTx(ctx context.Context, q *store.Queries, e Entri) (pgtype.UUID, error) {
	if q == nil {
		return pgtype.UUID{}, errors.New("queries tidak boleh nil")
	}
	if e.Aksi == "" {
		return pgtype.UUID{}, errors.New("aksi audit wajib diisi")
	}

	sebelumJSON, err := marshalOpsional(e.Sebelum)
	if err != nil {
		return pgtype.UUID{}, err
	}
	sesudahJSON, err := marshalOpsional(e.Sesudah)
	if err != nil {
		return pgtype.UUID{}, err
	}

	return q.CatatAudit(ctx, store.CatatAuditParams{
		WorkspaceID: e.WorkspaceID,
		AkunID:      e.AkunID,
		Aksi:        e.Aksi,
		ObjekTipe:   pgText(e.ObjekTipe),
		ObjekID:     pgText(e.ObjekID),
		Sebelum:     sebelumJSON,
		Sesudah:     sesudahJSON,
		Ip:          e.IP,
		RequestID:   pgText(e.RequestID),
	})
}

// Catat membuka transaksi workspace tersendiri untuk menulis satu baris audit.
func Catat(ctx context.Context, db *store.DB, e Entri) (pgtype.UUID, error) {
	var id pgtype.UUID
	err := db.WithWorkspaceTx(ctx, e.WorkspaceID, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		var err error
		id, err = CatatTx(ctx, q, e)
		return err
	})
	return id, err
}

func marshalOpsional(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	if b, ok := v.([]byte); ok {
		return b, nil
	}
	return json.Marshal(v)
}

func pgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}
