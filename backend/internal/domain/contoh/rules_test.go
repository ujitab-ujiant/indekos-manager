package contoh

import (
	"testing"

	"indekos/backend/internal/tenant"
)

func TestValidasiBuatProperti(t *testing.T) {
	ws := tenant.NewUUID()

	kasus := []struct {
		nama    string
		in      InputBuatProperti
		wantErr bool
		wantSlg string
	}{
		{
			nama:    "valid normalisasi huruf kecil dan spasi",
			in:      InputBuatProperti{WorkspaceID: ws, Nama: " Kos Mawar ", Slug: " Kos-Mawar "},
			wantErr: false,
			wantSlg: "kos-mawar",
		},
		{
			nama:    "tanpa workspace_id",
			in:      InputBuatProperti{Nama: "Kos Mawar", Slug: "kos-mawar"},
			wantErr: true,
		},
		{
			nama:    "nama kosong",
			in:      InputBuatProperti{WorkspaceID: ws, Nama: "   ", Slug: "kos-mawar"},
			wantErr: true,
		},
		{
			nama:    "slug mengandung spasi",
			in:      InputBuatProperti{WorkspaceID: ws, Nama: "Kos Mawar", Slug: "kos mawar"},
			wantErr: true,
		},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			_, slg, err := ValidasiBuatProperti(tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v, wantErr=%t", err, tc.wantErr)
			}
			if !tc.wantErr && slg != tc.wantSlg {
				t.Fatalf("slug=%q, ingin=%q", slg, tc.wantSlg)
			}
		})
	}
}
