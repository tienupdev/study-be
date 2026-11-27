// Package config loads runtime configuration from environment variables.
package config

import "os"

// Config holds all runtime configuration for the study-db service.
type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	ServerPort string
	PublicDir  string
}

// Load reads configuration from environment variables, falling back to sensible
// defaults that match the local PostgreSQL instance and docker-compose setup.
// For Supabase, set DB_HOST to your Supabase host (e.g. db.xxx.supabase.co),
// DB_PORT to 5432, DB_USER to postgres, DB_PASSWORD to your Supabase password,
// DB_NAME to postgres, and DBSSLMode to require.
func Load() Config {
	return Config{
		DBHost:     getenv("DB_HOST", "127.0.0.1"),
		DBPort:     getenv("DB_PORT", "5432"),
		DBUser:     getenv("DB_USER", "postgres"),
		DBPassword: getenv("DB_PASSWORD", "studypass"),
		DBName:     getenv("DB_NAME", "study_db"),
		DBSSLMode:  getenv("DB_SSL_MODE", "disable"),
		ServerPort: getenv("SERVER_PORT", "8080"),
		PublicDir:  getenv("PUBLIC_DIR", "public"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
