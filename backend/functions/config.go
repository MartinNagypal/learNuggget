package functions

import (
	"os"
	"strconv"
	"strings"
)

// Configuration comes from environment variables. Without any variables set,
// the values match local development (same behaviour as before).
//
//	APP_ENV                "production" turns on the Secure cookie, Gin release
//	                       mode and switches off Gin's access log (contains IPs)
//	LISTEN_ADDR            address the API listens on (dev ":3000",
//	                       production "127.0.0.1:3000" so only the proxy reaches it)
//	ALLOWED_ORIGINS        comma-separated CORS origins, e.g. "https://learnuggget.de"
//	TRUSTED_PROXIES        comma-separated proxy IPs (default "127.0.0.1,::1")
//	BACKUP_DIR             folder for nightly database backups; empty = no backups
//	BACKUP_RETENTION_DAYS  how many days backups are kept (default 7)
//	DB_PATH                path of the SQLite file (default "learNuggget.db")
//	STATIC_DIR             folder with the built frontend (dist). If set, the
//	                       backend serves it and expects the API under /api

var IsProduction = os.Getenv("APP_ENV") == "production"

var devOrigins = []string{
	"http://localhost:5174",
	"http://127.0.0.1:5174",
	"http://localhost:5173",
	"http://127.0.0.1:5173",
	"http://192.168.8.150:5173",
	"http://192.168.8.150:5174",
	"http://10.207.158.115:5173",
	"http://10.207.158.115:5174",
}

func ListenAddr() string {
	addr := os.Getenv("LISTEN_ADDR")
	if addr != "" {
		return addr
	}
	if IsProduction {
		return "127.0.0.1:3000"
	}
	return ":3000"
}

func AllowedOrigins() []string {
	origins := splitList(os.Getenv("ALLOWED_ORIGINS"))
	if len(origins) == 0 && !IsProduction {
		return devOrigins
	}
	return origins
}

func TrustedProxies() []string {
	proxies := splitList(os.Getenv("TRUSTED_PROXIES"))
	if len(proxies) == 0 {
		return []string{"127.0.0.1", "::1"}
	}
	return proxies
}

func BackupDir() string {
	return os.Getenv("BACKUP_DIR")
}

func BackupRetentionDays() int {
	days, convErr := strconv.Atoi(os.Getenv("BACKUP_RETENTION_DAYS"))
	if convErr != nil || days < 1 {
		return 7
	}
	return days
}

func DBPath() string {
	path := os.Getenv("DB_PATH")
	if path == "" {
		return "learNuggget.db"
	}
	return path
}

func StaticDir() string {
	return os.Getenv("STATIC_DIR")
}

// splitList turns "a, b,,c" into ["a" "b" "c"].
func splitList(value string) []string {
	var list []string
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			list = append(list, part)
		}
	}
	return list
}
