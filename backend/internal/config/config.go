package config

import (
	"log"
	"os"
	"strconv"
)

// Config dibaca dari environment variable / file .env. Kredensial tidak ditulis di kode
// (syarat Tahap 6 panduan). Lihat .env.example.
type Config struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBMaxOpen  int
	JWTSecret  []byte
	CORSOrigin string
}

func env(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// Load membaca konfigurasi dari environment variable, ditambah file .env bila ada.
func Load() Config {
	loadDotEnv(".env")
	maxOpen, err := strconv.Atoi(env("DB_MAX_OPEN", "25"))
	if err != nil || maxOpen < 1 {
		maxOpen = 25
	}
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 16 {
		log.Fatal("JWT_SECRET wajib diisi (minimal 16 karakter) di file .env atau environment variable")
	}
	return Config{
		Port:       env("PORT", "8080"),
		DBHost:     env("DB_HOST", "127.0.0.1"),
		DBPort:     env("DB_PORT", "3306"),
		DBUser:     env("DB_USER", "siakad_app"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     env("DB_NAME", "perkuliahan"),
		DBMaxOpen:  maxOpen,
		JWTSecret:  []byte(secret),
		CORSOrigin: env("CORS_ORIGIN", "*"),
	}
}