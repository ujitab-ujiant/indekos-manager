// Package mail menyediakan antarmuka pengiriman email transaksional dan driver SMTP.
package mail

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"strings"
)

// Pesan merepresentasikan email teks polos keluar.
type Pesan struct {
	Kepada    string
	Subjek    string
	TeksPolos string
}

// Pengirim adalah kontrak pengiriman email yang dapat ditukar (SMTP di dev/prod, Recorder di uji).
type Pengirim interface {
	Kirim(ctx context.Context, pesan Pesan) error
}

// SMTP mengirim email lewat server SMTP (mis. Mailpit localhost:1025 pada dev).
type SMTP struct {
	addr     string
	from     string
	username string
	password string
}

// NewSMTP membuat pengirim SMTP stdlib. Username/password boleh kosong untuk Mailpit lokal.
func NewSMTP(addr, from, username, password string) *SMTP {
	return &SMTP{
		addr:     strings.TrimSpace(addr),
		from:     bersihkanBaris(from),
		username: username,
		password: password,
	}
}

func (s *SMTP) Kirim(ctx context.Context, pesan Pesan) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	tujuan := bersihkanBaris(pesan.Kepada)
	subjek := bersihkanBaris(pesan.Subjek)
	if tujuan == "" {
		return fmt.Errorf("alamat email tujuan kosong")
	}

	host, _, err := net.SplitHostPort(s.addr)
	if err != nil {
		host = s.addr
	}
	var auth smtp.Auth
	if s.username != "" {
		auth = smtp.PlainAuth("", s.username, s.password, host)
	}

	var b strings.Builder
	b.WriteString("From: " + s.from + "\r\n")
	b.WriteString("To: " + tujuan + "\r\n")
	b.WriteString("Subject: " + subjek + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n\r\n")
	b.WriteString(pesan.TeksPolos)

	return smtp.SendMail(s.addr, auth, s.from, []string{tujuan}, []byte(b.String()))
}

func bersihkanBaris(v string) string {
	v = strings.ReplaceAll(v, "\r", "")
	v = strings.ReplaceAll(v, "\n", "")
	return strings.TrimSpace(v)
}
