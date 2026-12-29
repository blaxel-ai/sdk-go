package requestconfig

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/blaxel-ai/sdk-go/internal/apiwarning"
)

// hasMonotonic reports whether t carries a monotonic clock reading. Round(0)
// strips it, so the two differ exactly when one is present.
func hasMonotonic(t time.Time) bool {
	return t != t.Round(0)
}

// A workload resumed from a snapshot gets its wall clock stepped to the real
// time, but its monotonic clock carries on from the snapshot. An expiry that
// keeps a monotonic reading is compared on that clock, so a token that expired
// during the pause still looks valid. The cached expiry must be wall-clock only.
func TestClientCredentialsExpiryIsWallClockOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":7200,"token_type":"Bearer"}`))
	}))
	defer srv.Close()

	base, _ := url.Parse(srv.URL + "/")
	state := &OAuth2State{authPath: "/oauth/token"}
	cfg := &RequestConfig{
		Context:      context.Background(),
		ClientID:     "ws",
		ClientSecret: "secret",
		BaseURL:      base,
		HTTPClient:   srv.Client(),
	}

	tok, err := state.GetToken(cfg)
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if tok != "tok" {
		t.Fatalf("token = %q, want %q", tok, "tok")
	}

	info := state.find(cfg)
	if hasMonotonic(info.expiresAt) {
		t.Fatalf("cached expiry carries a monotonic reading (%v); after a snapshot resume it would hide the time spent paused", info.expiresAt)
	}
}

// An expiry that the wall clock has passed must not be reused, whatever the
// monotonic clock says.
func TestValidTokenRejectsWallClockExpiredToken(t *testing.T) {
	info := &oAuthTokenInfo{AccessToken: "tok", expiresAt: wallNow().Add(-time.Minute)}
	if got := info.validToken(); got != "" {
		t.Fatalf("validToken() = %q for an expired token, want empty", got)
	}

	info.expiresAt = wallNow().Add(time.Hour)
	if got := info.validToken(); got != "tok" {
		t.Fatalf("validToken() = %q for a fresh token, want %q", got, "tok")
	}
}

// The refresh-token flow falls back to expires_in when the new access token is
// not a JWT. That fallback expiry must be wall-clock only too, or needsRefresh
// would compare it on the monotonic clock after a snapshot resume.
func TestRefreshFallbackExpiryIsWallClockOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"opaque","refresh_token":"r2","expires_in":7200,"token_type":"Bearer"}`))
	}))
	defer srv.Close()

	base, _ := url.Parse(srv.URL + "/")
	cfg := &RequestConfig{Context: context.Background(), BaseURL: base, HTTPClient: srv.Client()}
	info := &oauth2RefreshTokenInfo{AccessToken: "old", RefreshToken: "r1"}

	if _, err := (&OAuth2RefreshState{}).redeem(cfg, info, &apiwarning.Pending{}); err != nil {
		t.Fatalf("redeem: %v", err)
	}
	if info.AccessToken != "opaque" {
		t.Fatalf("access token = %q, want %q", info.AccessToken, "opaque")
	}
	if hasMonotonic(info.ExpiresAt) {
		t.Fatalf("refresh fallback expiry carries a monotonic reading (%v); after a snapshot resume it would hide the time spent paused", info.ExpiresAt)
	}
}
