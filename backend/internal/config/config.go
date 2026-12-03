// Package config membaca konfigurasi dari variabel lingkungan.
//
// Keputusan: pembaca .env ditulis sendiri (stdlib) agar tidak menambah pustaka.
// Variabel yang sudah ada di lingkungan OS tidak pernah ditimpa oleh .env.
package config

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config memuat seluruh pengaturan proses. Rahasia tidak boleh dicetak.
type Config struct {
	Env       string
	Addr      string
	BaseURL   string
	BrandName string // nama merek belum final: selalu dari konfigurasi

	DatabaseURL      string // peran aplikasi (non-pemilik, RLS berlaku)
	DatabaseOwnerURL string // peran pemilik: migrasi dan konsol Dev Admin

	RunWorkerInAPI bool

	StorageLocalDir      string
	StorageSigningSecret string

	JWTSigningSecret string
	KTPEncryptionKey string // hex 64 karakter (32 byte AES-256)
	KTPHMACKey       string
	CookieSecure     bool

	RateLimitRPS   float64
	RateLimitBurst int

	WebDistDir   string
	SMTPAddr     string
	SMTPFrom     string
	SMTPUsername string
	SMTPPassword string
}

// String sengaja tidak menyertakan URL database maupun rahasia.
func (c Config) String() string {
	return fmt.Sprintf("Config{env=%s addr=%s brand=%s worker_in_api=%t}",
		c.Env, c.Addr, c.BrandName, c.RunWorkerInAPI)
}

// Load memuat .env (bila ada) lalu membaca variabel lingkungan.
// dotenvPaths dicoba berurutan; berkas yang tidak ada dilewati.
func Load(dotenvPaths ...string) (Config, error) {
	for _, p := range dotenvPaths {
		if err := loadDotEnv(p); err != nil {
			return Config{}, err
		}
	}
	return FromEnv()
}

// FromEnv membangun Config dari lingkungan saat ini dan memvalidasi nilai wajib.
func FromEnv() (Config, error) {
	c := Config{
		Env:                  getenv("APP_ENV", "development"),
		Addr:                 getenv("APP_ADDR", ":8080"),
		BaseURL:              getenv("APP_BASE_URL", "http://localhost:8080"),
		BrandName:            getenv("APP_BRAND_NAME", "Indekos"),
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		DatabaseOwnerURL:     os.Getenv("DATABASE_OWNER_URL"),
		StorageLocalDir:      getenv("STORAGE_LOCAL_DIR", "./storage"),
		StorageSigningSecret: os.Getenv("STORAGE_SIGNING_SECRET"),
		JWTSigningSecret:     os.Getenv("JWT_SIGNING_SECRET"),
		KTPEncryptionKey:     os.Getenv("KTP_ENCRYPTION_KEY"),
		KTPHMACKey:           os.Getenv("KTP_HMAC_KEY"),
		WebDistDir:           os.Getenv("WEB_DIST_DIR"),
		SMTPAddr:             getenv("SMTP_ADDR", "localhost:1025"),
		SMTPFrom:             getenv("SMTP_FROM", "no-reply@indekos.local"),
		SMTPUsername:         os.Getenv("SMTP_USERNAME"),
		SMTPPassword:         os.Getenv("SMTP_PASSWORD"),
	}
	var err error
	if c.CookieSecure, err = getbool("COOKIE_SECURE", c.Env != "development"); err != nil {
		return Config{}, err
	}
	if c.RunWorkerInAPI, err = getbool("RUN_WORKER_IN_API", true); err != nil {
		return Config{}, err
	}
	if c.RateLimitRPS, err = getfloat("RATE_LIMIT_RPS", 20); err != nil {
		return Config{}, err
	}
	burst, err := getfloat("RATE_LIMIT_BURST", 40)
	if err != nil {
		return Config{}, err
	}
	c.RateLimitBurst = int(burst)

	if err := c.validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}

func (c Config) validate() error {
	var errs []error
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL wajib diisi"))
	}
	if len(c.StorageSigningSecret) < 32 {
		errs = append(errs, errors.New("STORAGE_SIGNING_SECRET wajib diisi (minimal 32 karakter)"))
	}
	if len(c.JWTSigningSecret) < 32 {
		errs = append(errs, errors.New("JWT_SIGNING_SECRET wajib diisi (minimal 32 karakter)"))
	}
	if rawKey, err := hex.DecodeString(c.KTPEncryptionKey); err != nil || len(rawKey) != 32 {
		errs = append(errs, errors.New("KTP_ENCRYPTION_KEY wajib hex 64 karakter (32 byte AES-256)"))
	}
	if len(c.KTPHMACKey) < 32 {
		errs = append(errs, errors.New("KTP_HMAC_KEY wajib diisi (minimal 32 karakter)"))
	}
	if c.RateLimitRPS <= 0 || c.RateLimitBurst <= 0 {
		errs = append(errs, errors.New("RATE_LIMIT_RPS dan RATE_LIMIT_BURST harus > 0"))
	}
	return errors.Join(errs...)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getbool(key string, def bool) (bool, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("%s bukan boolean yang valid", key)
	}
	return b, nil
}

func getfloat(key string, def float64) (float64, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, fmt.Errorf("%s bukan angka yang valid", key)
	}
	return f, nil
}

// loadDotEnv membaca baris KEY=VALUE. Berkas tidak ada bukan galat.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("buka %s: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if _, exists := os.LookupEnv(k); !exists {
			if err := os.Setenv(k, v); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}
