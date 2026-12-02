package storage

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/url"
	"strconv"
	"testing"
	"time"
)

func TestLokalStorageDanSignedURL(t *testing.T) {
	dir := t.TempDir()
	st, err := NewLokal(dir, "http://localhost:8080", "rahasia-pengujian-storage-minimal-32-byte")
	if err != nil {
		t.Fatalf("NewLokal: %v", err)
	}

	ctx := context.Background()
	kunci := "ws-1/dokumen/contoh.txt"
	isi := []byte("berkas fiktif pengujian")

	n, err := st.Simpan(ctx, kunci, bytes.NewReader(isi))
	if err != nil || n != int64(len(isi)) {
		t.Fatalf("Simpan = (%d, %v), ingin (%d, nil)", n, err, len(isi))
	}

	rc, err := st.Buka(ctx, kunci)
	if err != nil {
		t.Fatalf("Buka: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil || !bytes.Equal(got, isi) {
		t.Fatalf("isi terbaca = %q (%v), ingin %q", got, err, isi)
	}

	// Validasi anti path traversal
	for _, kunciBuruk := range []string{"", "../rahasia.txt", "a/../../b", "/etc/passwd", `a\b`} {
		if _, err := st.Simpan(ctx, kunciBuruk, bytes.NewReader(isi)); !errors.Is(err, ErrKunciTidakValid) {
			t.Fatalf("Simpan(%q) err=%v, ingin ErrKunciTidakValid", kunciBuruk, err)
		}
	}

	// Verifikasi URL bertanda tangan sah dan kedaluwarsa
	rawURL, err := st.URLBertandaTangan(ctx, kunci, 5*time.Minute)
	if err != nil {
		t.Fatalf("URLBertandaTangan: %v", err)
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse URL: %v", err)
	}
	q := parsed.Query()
	exp, _ := strconv.ParseInt(q.Get("exp"), 10, 64)
	sig := q.Get("sig")

	if err := st.VerifikasiTandaTangan(q.Get("kunci"), exp, sig, time.Now()); err != nil {
		t.Fatalf("VerifikasiTandaTangan sah gagal: %v", err)
	}
	if err := st.VerifikasiTandaTangan(q.Get("kunci"), exp, "00deadbeef", time.Now()); !errors.Is(err, ErrTandaTanganTidakSah) {
		t.Fatalf("tanda tangan palsu harus ditolak, dapat: %v", err)
	}
	if err := st.VerifikasiTandaTangan(q.Get("kunci"), exp, sig, time.Now().Add(10*time.Minute)); !errors.Is(err, ErrTandaTanganTidakSah) {
		t.Fatalf("URL kedaluwarsa harus ditolak, dapat: %v", err)
	}

	if err := st.Hapus(ctx, kunci); err != nil {
		t.Fatalf("Hapus: %v", err)
	}
	if _, err := st.Buka(ctx, kunci); !errors.Is(err, ErrTidakDitemukan) {
		t.Fatalf("Buka setelah Hapus err=%v, ingin ErrTidakDitemukan", err)
	}
}
