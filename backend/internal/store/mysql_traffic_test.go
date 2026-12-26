package store

import (
	"testing"
	"unicode/utf8"
)

func TestNormalizeTrafficRange(t *testing.T) {
	cases := map[string]string{
		"":     TrafficRange24h,
		"1h":   TrafficRange1h,
		" 1H ": TrafficRange1h,
		"24h":  TrafficRange24h,
		"7d":   TrafficRange7d,
		"30d":  TrafficRange24h,
		"bad":  TrafficRange24h,
	}
	for in, want := range cases {
		if got := NormalizeTrafficRange(in); got != want {
			t.Fatalf("NormalizeTrafficRange(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestClassifyIPRisk(t *testing.T) {
	if got := ClassifyIPRisk(IPTrafficEntry{RateLimitedCount: 1}); got != "high" {
		t.Fatalf("expected high for rate-limited IP, got %q", got)
	}
	if got := ClassifyIPRisk(IPTrafficEntry{FailedLoginCount: 5}); got != "high" {
		t.Fatalf("expected high for 5 failed logins, got %q", got)
	}
	if got := ClassifyIPRisk(IPTrafficEntry{ForbiddenCount: 3}); got != "high" {
		t.Fatalf("expected high for 3 forbidden probes, got %q", got)
	}
	if got := ClassifyIPRisk(IPTrafficEntry{FailedLoginCount: 2}); got != "medium" {
		t.Fatalf("expected medium for 2 failed logins, got %q", got)
	}
	if got := ClassifyIPRisk(IPTrafficEntry{ForbiddenCount: 1}); got != "medium" {
		t.Fatalf("expected medium for 1 forbidden probe, got %q", got)
	}
	if got := ClassifyIPRisk(IPTrafficEntry{RequestCount: 20}); got != "low" {
		t.Fatalf("expected low for normal traffic, got %q", got)
	}
}

func TestTruncateUTF8(t *testing.T) {
	if got := truncateUTF8("  /api/test  ", 20); got != "/api/test" {
		t.Fatalf("unexpected trim result: %q", got)
	}
	multi := "ééééé" // 10 bytes
	got := truncateUTF8(multi, 5)
	if !utf8.ValidString(got) || len(got) > 5 {
		t.Fatalf("invalid truncated utf8: %q (len=%d)", got, len(got))
	}
}
