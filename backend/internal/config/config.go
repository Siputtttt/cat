package config

import (
	"bufio"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/go-sql-driver/mysql"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Env             string
	Port            string
	AllowedOrigins  []string
	DBHost          string
	DBPort          string
	DBUser          string
	DBPassword      string
	DBName          string
	DBTLS           string
	DBDSN           string
	CookieSecure       bool
	SessionTTLHours    int
	TrustedProxies     []string
	AdminName          string
	AdminEmail         string
	AdminPassword      string
	AdminRole          string
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
	FrontendURL        string
}

// GoogleOAuthEnabled reports whether all required Google OAuth settings are configured.
func (c Config) GoogleOAuthEnabled() bool {
	return c.GoogleClientID != "" && c.GoogleClientSecret != "" && c.GoogleRedirectURL != ""
}

// Load reads optional .env file (without overriding existing env vars) and returns Config.
func Load() Config {
	loadDotEnv(".env")

	env := getEnv("APP_ENV", "development")
	cookieSecureDefault := env == "production"
	allowedOrigins := parseCSV(getEnv("ALLOWED_ORIGINS", "http://localhost:5173"))
	defaultFrontendURL := "http://localhost:5173"
	if len(allowedOrigins) > 0 {
		defaultFrontendURL = allowedOrigins[0]
	}

	cfg := Config{
		Env:                env,
		Port:               getEnv("PORT", "8080"),
		AllowedOrigins:     allowedOrigins,
		DBHost:             getEnv("DB_HOST", ""),
		DBPort:             getEnv("DB_PORT", "3306"),
		DBUser:             getEnv("DB_USER", ""),
		DBPassword:         os.Getenv("DB_PASSWORD"),
		DBName:             getEnv("DB_NAME", ""),
		DBTLS:              getEnv("DB_TLS", ""),
		CookieSecure:       parseBool(getEnv("COOKIE_SECURE", ""), cookieSecureDefault),
		SessionTTLHours:    parseInt(getEnv("SESSION_TTL_HOURS", "168"), 168),
		TrustedProxies:     parseTrustedProxiesEnv(getEnv("TRUSTED_PROXIES", "")),
		AdminName:          getEnv("ADMIN_NAME", "Super Admin"),
		AdminEmail:         strings.ToLower(getEnv("ADMIN_EMAIL", "")),
		AdminPassword:      os.Getenv("ADMIN_PASSWORD"),
		AdminRole:          strings.ToLower(getEnv("ADMIN_ROLE", "superadmin")),
		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:  getEnv("GOOGLE_REDIRECT_URL", ""),
		FrontendURL:        strings.TrimRight(getEnv("FRONTEND_URL", defaultFrontendURL), "/"),
	}
	cfg.DBDSN = BuildMySQLDSN(cfg)
	return cfg
}

// BuildMySQLDSN safely formats split MySQL settings using go-sql-driver/mysql.
// Returns empty string when required connection fields are missing.
func BuildMySQLDSN(cfg Config) string {
	if cfg.DBHost == "" || cfg.DBUser == "" || cfg.DBName == "" {
		return ""
	}
	port := cfg.DBPort
	if port == "" {
		port = "3306"
	}

	mc := mysql.NewConfig()
	mc.User = cfg.DBUser
	mc.Passwd = cfg.DBPassword
	mc.Net = "tcp"
	mc.Addr = net.JoinHostPort(cfg.DBHost, port)
	mc.DBName = cfg.DBName
	mc.ParseTime = true
	mc.Loc = JakartaLocation()
	mc.Params = map[string]string{
		"charset":   "utf8mb4",
		"time_zone": "'+07:00'",
	}
	if cfg.DBTLS != "" {
		mc.TLSConfig = cfg.DBTLS
	}
	return mc.FormatDSN()
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = unquoteEnvValue(strings.TrimSpace(val))
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}

func unquoteEnvValue(val string) string {
	if len(val) >= 2 {
		if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
			return val[1 : len(val)-1]
		}
	}
	return val
}

func getEnv(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseBool(raw string, fallback bool) bool {
	if raw == "" {
		return fallback
	}
	val, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return val
}

func parseInt(raw string, fallback int) int {
	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return fallback
	}
	return val
}

func parseTrustedProxiesEnv(raw string) []string {
	if raw == "" {
		return []string{"127.0.0.0/8", "::1/128"}
	}
	if strings.EqualFold(raw, "none") {
		return nil
	}
	return parseCSV(raw)
}
