package contoh

import (
	"errors"
	"strings"
)

// ValidasiBuatProperti memeriksa kelengkapan dan bentuk dasar masukan secara murni.
func ValidasiBuatProperti(in InputBuatProperti) (nama, slug string, err error) {
	nama = strings.TrimSpace(in.Nama)
	slug = strings.ToLower(strings.TrimSpace(in.Slug))
	if !in.WorkspaceID.Valid {
		return "", "", errors.New("workspace_id wajib valid")
	}
	if nama == "" {
		return "", "", errors.New("nama properti wajib diisi")
	}
	if slug == "" || strings.ContainsAny(slug, " /\\") {
		return "", "", errors.New("slug properti tidak valid")
	}
	return nama, slug, nil
}
