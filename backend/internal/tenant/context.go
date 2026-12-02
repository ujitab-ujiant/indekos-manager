// Package tenant menyimpan identitas workspace dan request pada context.Context.
//
// Keputusan: UUID memakai pgtype.UUID (sudah ada di pgx) sehingga tidak perlu
// pustaka UUID tambahan dan cocok langsung dengan kode hasil sqlc.
package tenant

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

type ctxKey int

const (
	keyWorkspace ctxKey = iota
	keyRequestID
)

// ParseUUID menerima format baku 8-4-4-4-12 (huruf besar/kecil).
func ParseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		return pgtype.UUID{}, errors.New("uuid tidak valid")
	}
	return u, nil
}

// FormatUUID mengembalikan teks 8-4-4-4-12 huruf kecil; kosong bila tidak valid.
func FormatUUID(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	h := hex.EncodeToString(u.Bytes[:])
	return strings.Join([]string{h[0:8], h[8:12], h[12:16], h[16:20], h[20:32]}, "-")
}

// NewUUID membuat UUID v4 acak dari crypto/rand.
func NewUUID() pgtype.UUID {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("crypto/rand gagal: " + err.Error())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return pgtype.UUID{Bytes: b, Valid: true}
}

func WithWorkspaceID(ctx context.Context, id pgtype.UUID) context.Context {
	return context.WithValue(ctx, keyWorkspace, id)
}

func WorkspaceIDFromContext(ctx context.Context) (pgtype.UUID, bool) {
	id, ok := ctx.Value(keyWorkspace).(pgtype.UUID)
	return id, ok && id.Valid
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(keyRequestID).(string)
	return id
}
