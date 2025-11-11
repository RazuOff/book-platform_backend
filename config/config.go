package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	_ = godotenv.Load()
	if os.Getenv("JWT_SECRET") == "" {
		log.Println("warning: JWT_SECRET not set, using an insecure default for development")
		os.Setenv("JWT_SECRET", "change-me")
	}

	if os.Getenv("PG_HOST") == "" {
		os.Setenv("PG_HOST", "127.0.0.1")
	}
	if os.Getenv("PG_PORT") == "" {
		os.Setenv("PG_PORT", "5432")
	}
	if os.Getenv("PG_USER") == "" {
		os.Setenv("PG_USER", "postgres")
	}
	if os.Getenv("PG_PASSWORD") == "" {
		os.Setenv("PG_PASSWORD", "admin")
	}
	if os.Getenv("PG_DB") == "" {
		os.Setenv("PG_DB", "book_platform")
	}
}
