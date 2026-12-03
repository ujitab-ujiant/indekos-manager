package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

type ctxKey int

const keyIdentitas ctxKey = iota

// Identitas memuat aktor yang sudah diautentikasi dari access token JWT.
type Identitas struct {
	AkunID        pgtype.UUID
	SesiID        pgtype.UUID
	PeranPlatform string
	TOTPLolos     bool
}

func WithIdentitas(ctx context.Context, id Identitas) context.Context {
	return context.WithValue(ctx, keyIdentitas, id)
}

func IdentitasFromContext(ctx context.Context) (Identitas, bool) {
	id, ok := ctx.Value(keyIdentitas).(Identitas)
	return id, ok && id.AkunID.Valid
}
