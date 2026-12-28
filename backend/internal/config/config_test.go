package config

import (
	"testing"

	"github.com/go-sql-driver/mysql"
)

func TestBuildMySQLDSN(t *testing.T) {
	// Local root with empty password
	localDSN := BuildMySQLDSN(Config{
		DBHost: "127.0.0.1",
		DBPort: "3306",
		DBUser: "root",
		DBName: "tes-casn",
	})
	parsed, err := mysql.ParseDSN(localDSN)
	if err != nil {
		t.Fatalf("failed parsing local DSN: %v", err)
	}
	if parsed.User != "root" || parsed.Passwd != "" || parsed.DBName != "tes-casn" || parsed.Addr != "127.0.0.1:3306" || !parsed.ParseTime {
		t.Fatalf("unexpected parsed local DSN: %+v", parsed)
	}
	if parsed.Loc == nil || parsed.Loc.String() != TimezoneName {
		t.Fatalf("expected DSN Loc %s, got %v", TimezoneName, parsed.Loc)
	}
	if parsed.Params["time_zone"] != "'+07:00'" {
		t.Fatalf("expected time_zone '+07:00', got %q", parsed.Params["time_zone"])
	}

	// Password with special characters & TLS
	specialPass := `p@ss:w/rd?1#2`
	prodDSN := BuildMySQLDSN(Config{
		DBHost:     "db.internal",
		DBPort:     "3307",
		DBUser:     "casn_app",
		DBPassword: specialPass,
		DBName:     "tes-casn",
		DBTLS:      "true",
	})
	prodParsed, err := mysql.ParseDSN(prodDSN)
	if err != nil {
		t.Fatalf("failed parsing prod DSN: %v", err)
	}
	if prodParsed.Passwd != specialPass || prodParsed.TLSConfig != "true" || prodParsed.Addr != "db.internal:3307" {
		t.Fatalf("unexpected parsed prod DSN: %+v", prodParsed)
	}

	// Missing required field returns empty string
	if got := BuildMySQLDSN(Config{DBHost: "127.0.0.1"}); got != "" {
		t.Fatalf("expected empty DSN when user/name missing, got %q", got)
	}
}

func TestParseTrustedProxiesEnv(t *testing.T) {
	defaults := parseTrustedProxiesEnv("")
	if len(defaults) != 2 || defaults[0] != "127.0.0.0/8" || defaults[1] != "::1/128" {
		t.Fatalf("unexpected default trusted proxies: %v", defaults)
	}

	if got := parseTrustedProxiesEnv("none"); got != nil {
		t.Fatalf("expected nil for 'none', got %v", got)
	}
	if got := parseTrustedProxiesEnv("NONE"); got != nil {
		t.Fatalf("expected nil for 'NONE', got %v", got)
	}

	custom := parseTrustedProxiesEnv("127.0.0.1, 172.17.0.0/16 , ::1")
	if len(custom) != 3 || custom[0] != "127.0.0.1" || custom[1] != "172.17.0.0/16" || custom[2] != "::1" {
		t.Fatalf("unexpected custom trusted proxies: %v", custom)
	}
}
