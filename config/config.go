package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port   string
	DBHost string
	DBPort string
	DBUser string
	DBPass string
	DBName string
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:   get("PORT", "8080"),
		DBHost: get("DB_HOST", "127.0.0.1"),
		DBPort: get("DB_PORT", "3306"),
		DBUser: get("DB_USER", "root"),
		DBPass: get("DB_PASS", ""),
		DBName: get("DB_NAME", "projects_api"),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
