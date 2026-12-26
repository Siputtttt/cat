package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Env             string
	Port            string
	AllowedOrigins  []string
	DBDSN           string
	CookieSecure    bool
	SessionTTLHours int
}

// Load reads optional .env file (without overriding existing env vars) and returns Config.
func Load() Config {
	loadDotEnv(".env")

	env := getEnv("APP_ENV", "development")
	cookieSecureDefault := env == "production"

	return Config{
		Env:             env,
		Port:            getEnv("PORT", "8080"),
		AllowedOrigins:  parseCSV(getEnv("ALLOWED_ORIGINS", "http://localhost:5173")),
		DBDSN:           strings.TrimSpace(os.Getenv("DB_DSN")),
		CookieSecure:    parseBool(getEnv("COOKIE_SECURE", ""), cookieSecureDefault),
		SessionTTLHours: parseInt(getEnv("SESSION_TTL_HOURS", "168"), 168),
	}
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
		val = strings.TrimSpace(val)
		val = strings.Trim(val, `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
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
