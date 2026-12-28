package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"

	"github.com/Siputtttt/cat/backend/internal/store"
)

const (
	googleStateCookieName    = "tes_casn_oauth_state"
	googleVerifierCookieName = "tes_casn_oauth_verifier"
	googleNextCookieName     = "tes_casn_oauth_next"
	googleModeCookieName     = "tes_casn_oauth_mode"
	googleCookiePath         = "/"
	googleCookieMaxAge       = 300 // 5 minutes
	maxOAuthResponseBytes    = 1 << 20
	googleAuthMessageType    = "tes-casn:google-auth"
)

type googleOAuthEndpoints struct {
	authURL     string
	tokenURL    string
	userInfoURL string
	httpClient  *http.Client
}

func defaultGoogleOAuthEndpoints() googleOAuthEndpoints {
	return googleOAuthEndpoints{
		authURL:     "https://accounts.google.com/o/oauth2/v2/auth",
		tokenURL:    "https://oauth2.googleapis.com/token",
		userInfoURL: "https://openidconnect.googleapis.com/v1/userinfo",
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type googleTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

type googleUserInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func (s *apiServer) handleGoogleLogin(w http.ResponseWriter, r *http.Request) {
	if ok, retryAfter := s.authLimiter.allow("google:" + s.clientIP(r)); !ok {
		rejectRateLimited(w, r, retryAfter, "Terlalu banyak percobaan. Coba lagi sebentar.")
		return
	}
	if !s.cfg.GoogleOAuthEnabled() {
		s.redirectFrontendLoginError(w, r, "unavailable")
		return
	}

	state, err := randomBase64URL(32)
	if err != nil {
		s.logger.Error("generate oauth state failed", "error", err)
		s.redirectFrontendLoginError(w, r, "failed")
		return
	}
	codeVerifier, err := randomBase64URL(32)
	if err != nil {
		s.logger.Error("generate oauth pkce verifier failed", "error", err)
		s.redirectFrontendLoginError(w, r, "failed")
		return
	}
	codeChallenge := pkceChallengeS256(codeVerifier)
	nextPath := sanitizeRedirectPath(r.URL.Query().Get("next"))
	mode := "redirect"
	if r.URL.Query().Get("mode") == "popup" {
		mode = "popup"
	}

	setOAuthCookie(w, googleStateCookieName, state, s.cfg.CookieSecure)
	setOAuthCookie(w, googleVerifierCookieName, codeVerifier, s.cfg.CookieSecure)
	setOAuthCookie(w, googleNextCookieName, url.QueryEscape(nextPath), s.cfg.CookieSecure)
	setOAuthCookie(w, googleModeCookieName, mode, s.cfg.CookieSecure)

	params := url.Values{}
	params.Set("client_id", s.cfg.GoogleClientID)
	params.Set("redirect_uri", s.cfg.GoogleRedirectURL)
	params.Set("response_type", "code")
	params.Set("scope", "openid email profile")
	params.Set("state", state)
	params.Set("code_challenge", codeChallenge)
	params.Set("code_challenge_method", "S256")
	params.Set("prompt", "select_account")

	http.Redirect(w, r, s.googleOAuth.authURL+"?"+params.Encode(), http.StatusFound)
}

func (s *apiServer) handleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	if ok, retryAfter := s.authLimiter.allow("google_cb:" + s.clientIP(r)); !ok {
		rejectRateLimited(w, r, retryAfter, "Terlalu banyak percobaan. Coba lagi sebentar.")
		return
	}

	savedState := readAndClearOAuthCookie(w, r, googleStateCookieName, s.cfg.CookieSecure)
	codeVerifier := readAndClearOAuthCookie(w, r, googleVerifierCookieName, s.cfg.CookieSecure)
	rawNext := readAndClearOAuthCookie(w, r, googleNextCookieName, s.cfg.CookieSecure)
	mode := readAndClearOAuthCookie(w, r, googleModeCookieName, s.cfg.CookieSecure)
	isPopup := mode == "popup"
	decodedNext, _ := url.QueryUnescape(rawNext)
	nextPath := sanitizeRedirectPath(decodedNext)

	if !s.cfg.GoogleOAuthEnabled() {
		s.finishGoogleAuthError(w, r, isPopup, "unavailable")
		return
	}
	if oauthErr := strings.TrimSpace(r.URL.Query().Get("error")); oauthErr != "" {
		if oauthErr == "access_denied" {
			s.finishGoogleAuthError(w, r, isPopup, "cancelled")
			return
		}
		s.finishGoogleAuthError(w, r, isPopup, "failed")
		return
	}

	queryState := r.URL.Query().Get("state")
	if savedState == "" || queryState == "" || subtle.ConstantTimeCompare([]byte(queryState), []byte(savedState)) != 1 {
		s.finishGoogleAuthError(w, r, isPopup, "invalid_state")
		return
	}

	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" || codeVerifier == "" {
		s.finishGoogleAuthError(w, r, isPopup, "failed")
		return
	}

	accessToken, err := s.exchangeGoogleCode(r.Context(), code, codeVerifier)
	if err != nil {
		s.logger.Warn("google oauth token exchange failed", "error", err)
		s.finishGoogleAuthError(w, r, isPopup, "failed")
		return
	}

	info, err := s.fetchGoogleUserInfo(r.Context(), accessToken)
	if err != nil {
		s.logger.Warn("google oauth userinfo failed", "error", err)
		s.finishGoogleAuthError(w, r, isPopup, "failed")
		return
	}

	email := strings.ToLower(strings.TrimSpace(info.Email))
	sub := strings.TrimSpace(info.Sub)
	if !info.EmailVerified {
		s.finishGoogleAuthError(w, r, isPopup, "unverified_email")
		return
	}
	if sub == "" || email == "" || len(email) > 191 {
		s.finishGoogleAuthError(w, r, isPopup, "failed")
		return
	}
	if _, err := mail.ParseAddress(email); err != nil {
		s.finishGoogleAuthError(w, r, isPopup, "failed")
		return
	}

	user, _, err := s.store.FindOrCreateGoogleUser(r.Context(), sub, info.Name, email, info.Picture)
	if errors.Is(err, store.ErrConflict) {
		s.finishGoogleAuthError(w, r, isPopup, "account_conflict")
		return
	}
	if err != nil {
		s.logger.Error("google oauth find or create user failed", "error", err)
		s.finishGoogleAuthError(w, r, isPopup, "failed")
		return
	}

	if err := s.issueSession(r.Context(), w, user.ID); err != nil {
		s.logger.Error("google oauth issue session failed", "error", err)
		s.finishGoogleAuthError(w, r, isPopup, "failed")
		return
	}

	markTrafficUser(r, user.ID)
	fallbackURL := s.buildFrontendRedirect(nextPath, "auth", "google")
	if isPopup {
		s.writePopupResultHTML(w, r, map[string]any{
			"type": googleAuthMessageType,
			"ok":   true,
			"next": nextPath,
		}, fallbackURL)
		return
	}
	http.Redirect(w, r, fallbackURL, http.StatusFound)
}

func (s *apiServer) exchangeGoogleCode(ctx context.Context, code, codeVerifier string) (string, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", s.cfg.GoogleClientID)
	form.Set("client_secret", s.cfg.GoogleClientSecret)
	form.Set("redirect_uri", s.cfg.GoogleRedirectURL)
	form.Set("grant_type", "authorization_code")
	form.Set("code_verifier", codeVerifier)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.googleOAuth.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := s.googleOAuth.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token endpoint returned status %d", resp.StatusCode)
	}

	var tokenResp googleTokenResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxOAuthResponseBytes)).Decode(&tokenResp); err != nil {
		return "", err
	}
	if strings.TrimSpace(tokenResp.AccessToken) == "" {
		return "", errors.New("missing access_token in google token response")
	}
	return tokenResp.AccessToken, nil
}

func (s *apiServer) fetchGoogleUserInfo(ctx context.Context, accessToken string) (googleUserInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.googleOAuth.userInfoURL, nil)
	if err != nil {
		return googleUserInfo{}, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := s.googleOAuth.httpClient.Do(req)
	if err != nil {
		return googleUserInfo{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return googleUserInfo{}, fmt.Errorf("userinfo endpoint returned status %d", resp.StatusCode)
	}

	var info googleUserInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxOAuthResponseBytes)).Decode(&info); err != nil {
		return googleUserInfo{}, err
	}
	return info, nil
}

func (s *apiServer) finishGoogleAuthError(w http.ResponseWriter, r *http.Request, isPopup bool, code string) {
	fallbackURL := s.buildFrontendRedirect("/login", "oauth_error", code)
	if isPopup {
		s.writePopupResultHTML(w, r, map[string]any{
			"type":  googleAuthMessageType,
			"ok":    false,
			"error": code,
		}, fallbackURL)
		return
	}
	http.Redirect(w, r, fallbackURL, http.StatusFound)
}

func (s *apiServer) redirectFrontendLoginError(w http.ResponseWriter, r *http.Request, code string) {
	http.Redirect(w, r, s.buildFrontendRedirect("/login", "oauth_error", code), http.StatusFound)
}

func (s *apiServer) frontendOrigin() string {
	base := strings.TrimRight(s.cfg.FrontendURL, "/")
	if base == "" {
		return "http://localhost:5173"
	}
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "http://localhost:5173"
	}
	return u.Scheme + "://" + u.Host
}

func (s *apiServer) writePopupResultHTML(w http.ResponseWriter, r *http.Request, payload map[string]any, fallbackURL string) {
	nonce, err := randomBase64URL(16)
	if err != nil {
		http.Redirect(w, r, fallbackURL, http.StatusFound)
		return
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		payloadJSON = []byte(`{"type":"tes-casn:google-auth","ok":false,"error":"failed"}`)
	}
	originJSON, _ := json.Marshal(s.frontendOrigin())
	fallbackJSON, _ := json.Marshal(fallbackURL)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'")
	w.WriteHeader(http.StatusOK)

	_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="id">
<head><meta charset="utf-8"><title>Autentikasi Google</title></head>
<body>
<script nonce="%s">
(function () {
  var payload = %s;
  var targetOrigin = %s;
  var fallbackUrl = %s;
  var delivered = false;
  if (window.opener && !window.opener.closed) {
    try {
      window.opener.postMessage(payload, targetOrigin);
      delivered = true;
    } catch (e) {}
  }
  if (typeof BroadcastChannel === 'function') {
    try {
      var ch = new BroadcastChannel(payload.type);
      ch.postMessage(payload);
      ch.close();
      delivered = true;
    } catch (e) {}
  }
  if (delivered) {
    window.close();
    setTimeout(function () { window.location.replace(fallbackUrl); }, 600);
  } else {
    window.location.replace(fallbackUrl);
  }
})();
</script>
</body>
</html>`, nonce, payloadJSON, originJSON, fallbackJSON)
}

func (s *apiServer) buildFrontendRedirect(path, key, value string) string {
	base := strings.TrimRight(s.cfg.FrontendURL, "/")
	if base == "" {
		base = "http://localhost:5173"
	}
	u, err := url.Parse(path)
	if err != nil {
		u = &url.URL{Path: "/dashboard"}
	}
	if u.Path == "" {
		u.Path = "/dashboard"
	}
	q := u.Query()
	q.Set(key, value)
	u.RawQuery = q.Encode()
	return base + u.RequestURI()
}

func sanitizeRedirectPath(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || !strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "//") {
		return "/dashboard"
	}
	if strings.ContainsAny(trimmed, "\\\r\n\t") {
		return "/dashboard"
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return "/dashboard"
	}
	return parsed.RequestURI()
}

func randomBase64URL(byteLen int) (string, error) {
	buf := make([]byte, byteLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func pkceChallengeS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func setOAuthCookie(w http.ResponseWriter, name, value string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     googleCookiePath,
		MaxAge:   googleCookieMaxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func readAndClearOAuthCookie(w http.ResponseWriter, r *http.Request, name string, secure bool) string {
	val := ""
	if c, err := r.Cookie(name); err == nil {
		val = c.Value
	}
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     googleCookiePath,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	return val
}
