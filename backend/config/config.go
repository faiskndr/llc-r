package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	Port  string
	DBDSN string
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		if os.Getenv("VERCEL") != "" {
			dsn = filepath.Join(os.TempDir(), "llc_r.db")
		} else {
			dsn = "llc_r.db"
		}
	}

	return Config{
		Port:  port,
		DBDSN: dsn,
	}
}

