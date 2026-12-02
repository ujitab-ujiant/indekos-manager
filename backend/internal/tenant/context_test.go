package tenant

import (
	"context"
	"testing"
)

func TestUUIDDanContext(t *testing.T) {
	kasus := []struct {
		nama  string
		input string
		valid bool
	}{
		{nama: "valid huruf kecil", input: "11111111-1111-1111-1111-111111111111", valid: true},
		{nama: "valid huruf besar", input: "AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE", valid: true},
		{nama: "kosong", input: "", valid: false},
		{nama: "format salah", input: "bukan-uuid", valid: false},
	}

	for _, tc := range kasus {
		t.Run(tc.nama, func(t *testing.T) {
			u, err := ParseUUID(tc.input)
			if (err == nil) != tc.valid {
				t.Fatalf("ParseUUID(%q) err=%v, ingin valid=%t", tc.input, err, tc.valid)
			}
			if tc.valid && FormatUUID(u) == "" {
				t.Fatalf("FormatUUID hasil kosong untuk %q", tc.input)
			}
		})
	}

	id := NewUUID()
	if !id.Valid || len(FormatUUID(id)) != 36 {
		t.Fatalf("NewUUID tidak valid: %q", FormatUUID(id))
	}

	ctx := WithWorkspaceID(context.Background(), id)
	got, ok := WorkspaceIDFromContext(ctx)
	if !ok || FormatUUID(got) != FormatUUID(id) {
		t.Fatalf("WorkspaceIDFromContext = %v (%t), ingin %v", got, ok, id)
	}

	ctx = WithRequestID(ctx, "req-123")
	if reqID := RequestIDFromContext(ctx); reqID != "req-123" {
		t.Fatalf("RequestIDFromContext = %q, ingin req-123", reqID)
	}
}
