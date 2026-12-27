package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Siputtttt/cat/backend/internal/auth"
	"github.com/Siputtttt/cat/backend/internal/config"
	"github.com/Siputtttt/cat/backend/internal/store"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func jsonResponse(status int, payload any) *http.Response {
	raw, _ := json.Marshal(payload)
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(raw)),
	}
}

type testLogWriter struct{ t *testing.T }

func (w testLogWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimSpace(string(p)))
	return len(p), nil
}

func newTestGoogleServer(t *testing.T, st *fakeStore, cfg config.Config, endpoints googleOAuthEndpoints) *apiServer {
	t.Helper()
	logger := slog.New(slog.NewTextHandler(testLogWriter{t: t}, nil))
	return &apiServer{
		cfg:           cfg,
		logger:        logger,
		store:         st,
		globalLimiter: newIPRateLimiter(120, time.Minute),
		authLimiter:   newIPRateLimiter(20, time.Minute),
		submitLimiter: newIPRateLimiter(30, time.Minute),
		uploadLimiter: newIPRateLimiter(20, time.Minute),
		googleOAuth:   endpoints,
	}
}

func testGoogleConfig() config.Config {
	return config.Config{
		Env:                "test",
		AllowedOrigins:     []string{"http://localhost:5173"},
		CookieSecure:       false,
		SessionTTLHours:    24,
		GoogleClientID:     "test-client-id.apps.googleusercontent.com",
		GoogleClientSecret: "test-client-secret",
		GoogleRedirectURL:  "http://localhost:5173/api/auth/google/callback",
		FrontendURL:        "http://localhost:5173",
	}
}

func cookieByName(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestGoogleOAuth_FullFlowCreatesUserAndIssuesSession(t *testing.T) {
	var receivedVerifier string
	var receivedRedirect string
	var receivedClientSecret string

	tokenURL := "https://token.test/oauth"
	userInfoURL := "https://userinfo.test/me"
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			switch r.URL.String() {
			case tokenURL:
				if err := r.ParseForm(); err != nil {
					t.Fatalf("parse form: %v", err)
				}
				receivedVerifier = r.Form.Get("code_verifier")
				receivedRedirect = r.Form.Get("redirect_uri")
				receivedClientSecret = r.Form.Get("client_secret")
				return jsonResponse(http.StatusOK, map[string]string{
					"access_token": "mock-access-token",
					"token_type":   "Bearer",
				}), nil
			case userInfoURL:
				if r.Header.Get("Authorization") != "Bearer mock-access-token" {
					return jsonResponse(http.StatusUnauthorized, map[string]string{"error": "unauthorized"}), nil
				}
				return jsonResponse(http.StatusOK, map[string]any{
					"sub":            "google-sub-12345",
					"email":          "Peserta@Example.com",
					"email_verified": true,
					"name":           "Peserta CPNS",
					"picture":        "https://lh3.googleusercontent.com/a/avatar-123",
				}), nil
			default:
				return jsonResponse(http.StatusNotFound, map[string]string{"error": "not found"}), nil
			}
		}),
	}

	st := newFakeStore()
	cfg := testGoogleConfig()
	srv := newTestGoogleServer(t, st, cfg, googleOAuthEndpoints{
		authURL:     "https://accounts.google.com/o/oauth2/v2/auth",
		tokenURL:    tokenURL,
		userInfoURL: userInfoURL,
		httpClient:  client,
	})

	// Step 1: start OAuth flow with a valid relative next path.
	startReq := httptest.NewRequest(http.MethodGet, "/api/auth/google?next=/dashboard/latihan", nil)
	startRec := httptest.NewRecorder()
	srv.handleGoogleLogin(startRec, startReq)

	if startRec.Code != http.StatusFound {
		t.Fatalf("expected 302 from start, got %d", startRec.Code)
	}
	loc, err := url.Parse(startRec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse redirect location: %v", err)
	}
	if loc.Query().Get("code_challenge_method") != "S256" || loc.Query().Get("code_challenge") == "" {
		t.Fatalf("expected PKCE S256 challenge in redirect URL, got %s", loc.String())
	}

	startCookies := startRec.Result().Cookies()
	stateCookie := cookieByName(startCookies, googleStateCookieName)
	verifierCookie := cookieByName(startCookies, googleVerifierCookieName)
	nextCookie := cookieByName(startCookies, googleNextCookieName)
	if stateCookie == nil || verifierCookie == nil || nextCookie == nil {
		t.Fatal("expected state, verifier, and next cookies to be set")
	}
	if !stateCookie.HttpOnly || !verifierCookie.HttpOnly || stateCookie.Path != googleCookiePath {
		t.Fatalf("expected oauth cookies to be HttpOnly and scoped to %s", googleCookiePath)
	}

	// Step 2: complete callback with matching state.
	cbReq := httptest.NewRequest(http.MethodGet, "/api/auth/google/callback?code=auth-code-1&state="+url.QueryEscape(stateCookie.Value), nil)
	cbReq.AddCookie(stateCookie)
	cbReq.AddCookie(verifierCookie)
	cbReq.AddCookie(nextCookie)
	cbRec := httptest.NewRecorder()
	srv.handleGoogleCallback(cbRec, cbReq)

	if cbRec.Code != http.StatusFound {
		t.Fatalf("expected 302 from callback, got %d", cbRec.Code)
	}
	if got := cbRec.Header().Get("Location"); got != "http://localhost:5173/dashboard/latihan?auth=google" {
		t.Fatalf("unexpected callback redirect: %s", got)
	}
	if receivedVerifier != verifierCookie.Value {
		t.Fatalf("expected PKCE verifier %q, got %q", verifierCookie.Value, receivedVerifier)
	}
	if receivedRedirect != cfg.GoogleRedirectURL {
		t.Fatalf("expected redirect_uri %q, got %q", cfg.GoogleRedirectURL, receivedRedirect)
	}
	if receivedClientSecret != cfg.GoogleClientSecret {
		t.Fatal("expected client_secret to be sent server-side to token endpoint")
	}

	sessionCookie := cookieByName(cbRec.Result().Cookies(), auth.SessionCookieName)
	if sessionCookie == nil || sessionCookie.Value == "" || !sessionCookie.HttpOnly {
		t.Fatal("expected HttpOnly session cookie to be issued")
	}
	clearedState := cookieByName(cbRec.Result().Cookies(), googleStateCookieName)
	if clearedState == nil || clearedState.MaxAge != -1 {
		t.Fatal("expected oauth state cookie to be cleared immediately")
	}

	u, ok := st.usersByEmail["peserta@example.com"]
	if !ok || u.GoogleID != "google-sub-12345" || u.Role != auth.RoleUser || u.PasswordHash != "" {
		t.Fatalf("unexpected created google user: %+v (ok=%v)", u, ok)
	}
	if u.AvatarURL == nil || *u.AvatarURL != "https://lh3.googleusercontent.com/a/avatar-123" {
		t.Fatalf("expected google avatar_url to be saved, got %v", u.AvatarURL)
	}
}

func TestGoogleOAuth_CallbackRejections(t *testing.T) {
	t.Run("state mismatch", func(t *testing.T) {
		srv := newTestGoogleServer(t, newFakeStore(), testGoogleConfig(), defaultGoogleOAuthEndpoints())
		req := httptest.NewRequest(http.MethodGet, "/api/auth/google/callback?code=abc&state=wrong", nil)
		req.AddCookie(&http.Cookie{Name: googleStateCookieName, Value: "expected"})
		req.AddCookie(&http.Cookie{Name: googleVerifierCookieName, Value: "verifier"})
		rec := httptest.NewRecorder()
		srv.handleGoogleCallback(rec, req)

		if got := rec.Header().Get("Location"); got != "http://localhost:5173/login?oauth_error=invalid_state" {
			t.Fatalf("expected invalid_state redirect, got %s", got)
		}
	})

	t.Run("access denied cancelled", func(t *testing.T) {
		srv := newTestGoogleServer(t, newFakeStore(), testGoogleConfig(), defaultGoogleOAuthEndpoints())
		req := httptest.NewRequest(http.MethodGet, "/api/auth/google/callback?error=access_denied", nil)
		rec := httptest.NewRecorder()
		srv.handleGoogleCallback(rec, req)

		if got := rec.Header().Get("Location"); got != "http://localhost:5173/login?oauth_error=cancelled" {
			t.Fatalf("expected cancelled redirect, got %s", got)
		}
	})

	t.Run("unverified email rejected", func(t *testing.T) {
		tokenURL := "https://token.test/oauth"
		userInfoURL := "https://userinfo.test/me"
		client := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() == tokenURL {
					return jsonResponse(http.StatusOK, map[string]string{"access_token": "tok"}), nil
				}
				return jsonResponse(http.StatusOK, map[string]any{
					"sub":            "sub-unverified",
					"email":          "user@example.com",
					"email_verified": false,
					"name":           "User",
				}), nil
			}),
		}

		srv := newTestGoogleServer(t, newFakeStore(), testGoogleConfig(), googleOAuthEndpoints{
			tokenURL:    tokenURL,
			userInfoURL: userInfoURL,
			httpClient:  client,
		})
		req := httptest.NewRequest(http.MethodGet, "/api/auth/google/callback?code=c1&state=s1", nil)
		req.AddCookie(&http.Cookie{Name: googleStateCookieName, Value: "s1"})
		req.AddCookie(&http.Cookie{Name: googleVerifierCookieName, Value: "v1"})
		rec := httptest.NewRecorder()
		srv.handleGoogleCallback(rec, req)

		if got := rec.Header().Get("Location"); got != "http://localhost:5173/login?oauth_error=unverified_email" {
			t.Fatalf("expected unverified_email redirect, got %s", got)
		}
	})

	t.Run("account conflict when email linked to different google_id", func(t *testing.T) {
		st := newFakeStore()
		st.usersByEmail["user@example.com"] = store.UserRow{
			ID:       "u-existing",
			Name:     "Existing",
			Email:    "user@example.com",
			GoogleID: "google-sub-original",
			RoleID:   auth.RoleIDUser,
			Role:     auth.RoleUser,
		}
		tokenURL := "https://token.test/oauth"
		userInfoURL := "https://userinfo.test/me"
		client := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.String() == tokenURL {
					return jsonResponse(http.StatusOK, map[string]string{"access_token": "tok"}), nil
				}
				return jsonResponse(http.StatusOK, map[string]any{
					"sub":            "google-sub-other",
					"email":          "user@example.com",
					"email_verified": true,
					"name":           "Other",
				}), nil
			}),
		}

		srv := newTestGoogleServer(t, st, testGoogleConfig(), googleOAuthEndpoints{
			tokenURL:    tokenURL,
			userInfoURL: userInfoURL,
			httpClient:  client,
		})
		req := httptest.NewRequest(http.MethodGet, "/api/auth/google/callback?code=c1&state=s1", nil)
		req.AddCookie(&http.Cookie{Name: googleStateCookieName, Value: "s1"})
		req.AddCookie(&http.Cookie{Name: googleVerifierCookieName, Value: "v1"})
		rec := httptest.NewRecorder()
		srv.handleGoogleCallback(rec, req)

		if got := rec.Header().Get("Location"); got != "http://localhost:5173/login?oauth_error=account_conflict" {
			t.Fatalf("expected account_conflict redirect, got %s", got)
		}
	})

	t.Run("disabled config redirects cleanly", func(t *testing.T) {
		cfg := testGoogleConfig()
		cfg.GoogleClientSecret = ""
		srv := newTestGoogleServer(t, newFakeStore(), cfg, defaultGoogleOAuthEndpoints())
		req := httptest.NewRequest(http.MethodGet, "/api/auth/google", nil)
		rec := httptest.NewRecorder()
		srv.handleGoogleLogin(rec, req)

		if got := rec.Header().Get("Location"); got != "http://localhost:5173/login?oauth_error=unavailable" {
			t.Fatalf("expected unavailable redirect, got %s", got)
		}
	})
}

func TestGoogleOAuth_PasswordLoginRejectedForGoogleOnlyAccount(t *testing.T) {
	st := newFakeStore()
	st.usersByEmail["googleonly@example.com"] = store.UserRow{
		ID:       "u-google-1",
		Name:     "Google User",
		Email:    "googleonly@example.com",
		GoogleID: "sub-999",
		RoleID:   auth.RoleIDUser,
		Role:     auth.RoleUser,
	}
	handler := NewHandler(testGoogleConfig(), slog.New(slog.NewTextHandler(io.Discard, nil)), st)

	body := bytes.NewBufferString(`{"email":"googleonly@example.com","password":"somepassword"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Google") {
		t.Fatalf("expected Google sign-in hint, got %s", rec.Body.String())
	}
}

func TestGoogleOAuth_PopupModePostsMessageAndCloses(t *testing.T) {
	tokenURL := "https://token.test/oauth"
	userInfoURL := "https://userinfo.test/me"
	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() == tokenURL {
				return jsonResponse(http.StatusOK, map[string]string{"access_token": "tok"}), nil
			}
			return jsonResponse(http.StatusOK, map[string]any{
				"sub":            "sub-popup-1",
				"email":          "popup@example.com",
				"email_verified": true,
				"name":           "Popup User",
			}), nil
		}),
	}
	srv := newTestGoogleServer(t, newFakeStore(), testGoogleConfig(), googleOAuthEndpoints{
		authURL:     "https://accounts.google.com/o/oauth2/v2/auth",
		tokenURL:    tokenURL,
		userInfoURL: userInfoURL,
		httpClient:  client,
	})

	startReq := httptest.NewRequest(http.MethodGet, "/api/auth/google?mode=popup&next=/dashboard", nil)
	startRec := httptest.NewRecorder()
	srv.handleGoogleLogin(startRec, startReq)

	startCookies := startRec.Result().Cookies()
	stateCookie := cookieByName(startCookies, googleStateCookieName)
	verifierCookie := cookieByName(startCookies, googleVerifierCookieName)
	nextCookie := cookieByName(startCookies, googleNextCookieName)
	modeCookie := cookieByName(startCookies, googleModeCookieName)
	if modeCookie == nil || modeCookie.Value != "popup" {
		t.Fatalf("expected popup mode cookie, got %+v", modeCookie)
	}

	cbReq := httptest.NewRequest(http.MethodGet, "/api/auth/google/callback?code=c1&state="+url.QueryEscape(stateCookie.Value), nil)
	cbReq.AddCookie(stateCookie)
	cbReq.AddCookie(verifierCookie)
	cbReq.AddCookie(nextCookie)
	cbReq.AddCookie(modeCookie)
	cbRec := httptest.NewRecorder()
	srv.handleGoogleCallback(cbRec, cbReq)

	if cbRec.Code != http.StatusOK {
		t.Fatalf("expected 200 HTML popup response, got %d", cbRec.Code)
	}
	csp := cbRec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'nonce-") {
		t.Fatalf("expected strict nonce CSP header, got %q", csp)
	}
	body := cbRec.Body.String()
	if !strings.Contains(body, `"type":"tes-casn:google-auth"`) || !strings.Contains(body, `"ok":true`) {
		t.Fatalf("expected postMessage success payload in HTML, got %s", body)
	}
	if !strings.Contains(body, "BroadcastChannel") {
		t.Fatalf("expected BroadcastChannel fallback in popup HTML, got %s", body)
	}
	if !strings.Contains(body, `"http://localhost:5173"`) {
		t.Fatalf("expected strict targetOrigin in popup HTML, got %s", body)
	}
	if sessionCookie := cookieByName(cbRec.Result().Cookies(), auth.SessionCookieName); sessionCookie == nil || !sessionCookie.HttpOnly {
		t.Fatal("expected HttpOnly session cookie in popup callback")
	}
	if clearedMode := cookieByName(cbRec.Result().Cookies(), googleModeCookieName); clearedMode == nil || clearedMode.MaxAge != -1 {
		t.Fatal("expected oauth mode cookie to be cleared")
	}

	// Popup error path should also emit postMessage HTML instead of redirect.
	errReq := httptest.NewRequest(http.MethodGet, "/api/auth/google/callback?error=access_denied", nil)
	errReq.AddCookie(&http.Cookie{Name: googleModeCookieName, Value: "popup"})
	errRec := httptest.NewRecorder()
	srv.handleGoogleCallback(errRec, errReq)
	if errRec.Code != http.StatusOK || !strings.Contains(errRec.Body.String(), `"error":"cancelled"`) {
		t.Fatalf("expected popup cancelled payload, got code=%d body=%s", errRec.Code, errRec.Body.String())
	}
}

func TestSanitizeRedirectPath(t *testing.T) {
	cases := map[string]string{
		"":                         "/dashboard",
		"/dashboard/latihan":       "/dashboard/latihan",
		"/review/abc?tab=wrong":    "/review/abc?tab=wrong",
		"//evil.com":               "/dashboard",
		"https://evil.com/phish":   "/dashboard",
		"/\\evil.com":              "/dashboard",
		"dashboard":                "/dashboard",
		"/ok\r\nSet-Cookie: evil":  "/dashboard",
	}
	for in, want := range cases {
		if got := sanitizeRedirectPath(in); got != want {
			t.Errorf("sanitizeRedirectPath(%q) = %q, want %q", in, got, want)
		}
	}
}
