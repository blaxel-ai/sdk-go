// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package requestconfig

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/blaxel-ai/sdk-go/internal/apiwarning"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

var OAuth2Cache = newOAuth2Cache("/oauth/token")

// OAuth2RefreshCache is a global cache for OAuth2 refresh token flow
var OAuth2RefreshCache = &OAuth2RefreshState{}

func newOAuth2Cache(tokenUrls ...string) map[string]*OAuth2State {
	state := make(map[string]*OAuth2State, len(tokenUrls))
	for _, url := range tokenUrls {
		state[url] = &OAuth2State{authPath: url}
	}
	return state
}

// OAuth2State represents the OAuth2 provider configuration and manages token
// caching.
type OAuth2State struct {
	authPath string
	entries  sync.Map // map[oAuth2ClientCredentials]*oAuthTokenInfo
}

type oAuth2ClientCredentials struct {
	ClientID     string
	ClientSecret string
}

type oAuthTokenInfo struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`

	expiresAt     time.Time
	reqTokenMutex sync.Mutex
}

func (tok *oAuthTokenInfo) reset() {
	tok.AccessToken = ""
	tok.ExpiresIn = 0
	tok.expiresAt = time.Time{}
}

// wallNow is time.Now without its monotonic reading.
//
// Token expiry must be compared on the wall clock. Go compares two times on
// their monotonic readings when both carry one, and the monotonic clock does
// not count time a workload spent suspended: a VM resumed from a snapshot
// (scale-to-zero) gets its wall clock stepped back to the real time on wake,
// but its monotonic clock carries on from where the snapshot stopped. An expiry
// computed from time.Now() would then look hours younger than it is, and the
// SDK would keep sending a token the server already considers expired.
func wallNow() time.Time {
	return time.Now().Round(0)
}

func (auth *oAuthTokenInfo) validToken() string {
	if auth.AccessToken != "" && wallNow().Before(auth.expiresAt.Add(-10*time.Second)) {
		return auth.AccessToken
	}
	return ""
}

func (state *OAuth2State) GetToken(cfg *RequestConfig) (string, error) {
	tokenInfo := state.find(cfg)

	valid := tokenInfo.validToken()
	if valid != "" {
		return valid, nil
	}

	// Deferred before the lock, so the warnings are reported after the unlock:
	// a warning handler that calls the API asks for a token too.
	var warnings apiwarning.Pending
	defer warnings.Flush()

	tokenInfo.reqTokenMutex.Lock()
	defer tokenInfo.reqTokenMutex.Unlock()

	tokenInfo.reset()

	authUrl, err := state.authUrl(cfg)
	if err != nil {
		return "", err
	}

	// Create JSON body with grant_type
	bodyJSON := []byte(`{"grant_type":"client_credentials"}`)
	oAuthReq, err := http.NewRequestWithContext(cfg.Context, http.MethodPost, authUrl, strings.NewReader(string(bodyJSON)))
	if err != nil {
		return "", fmt.Errorf("requestconfig: failed to create OAuth2 token request: %w", err)
	}

	encoded := base64.StdEncoding.EncodeToString(fmt.Appendf(nil, "%s:%s", cfg.ClientID, cfg.ClientSecret))
	oAuthReq.Header.Set("Authorization", fmt.Sprintf("Basic %s", encoded))
	oAuthReq.Header.Set("Content-Type", "application/json")

	handler := cfg.HTTPClient.Do
	if cfg.CustomHTTPDoer != nil {
		handler = cfg.CustomHTTPDoer.Do
	}

	oauthRes, err := handler(oAuthReq)
	warnings.Add(oauthRes)
	if err != nil {
		return "", fmt.Errorf("requestconfig: OAuth2 token request failed: %w", err)
	}
	defer oauthRes.Body.Close()

	if oauthRes.StatusCode != http.StatusOK {
		return "", fmt.Errorf("requestconfig: OAuth2 token request returned status %d, expected %d", oauthRes.StatusCode, http.StatusOK)
	}

	contents, err := io.ReadAll(oauthRes.Body)
	if err != nil {
		return "", fmt.Errorf("requestconfig: failed to read OAuth2 token response: %w", err)
	}

	err = json.Unmarshal(contents, tokenInfo)
	if err != nil {
		return "", fmt.Errorf("requestconfig: failed to parse OAuth2 token response: %w", err)
	}

	if tokenInfo.AccessToken == "" {
		return "", fmt.Errorf("requestconfig: OAuth2 token response missing access_token")
	}

	tokenInfo.expiresAt = wallNow().Add(time.Duration(tokenInfo.ExpiresIn) * time.Second)

	return tokenInfo.AccessToken, nil
}

func (r *OAuth2State) find(cfg *RequestConfig) *oAuthTokenInfo {
	key := oAuth2ClientCredentials{cfg.ClientID, cfg.ClientSecret}
	resp, ok := r.entries.Load(key)
	if !ok {
		resp, _ = r.entries.LoadOrStore(key, new(oAuthTokenInfo))
	}

	return resp.(*oAuthTokenInfo)
}

func (state *OAuth2State) authUrl(cfg *RequestConfig) (string, error) {
	authUrl, err := cfg.tokenURL(state.authPath)
	if err != nil {
		err = fmt.Errorf("requestconfig: failed to parse OAuth2 token URL: %w", err)
		return "", err
	}
	// Don't add grant_type as query param - it's sent in JSON body
	return authUrl.String(), nil
}

// refreshTimeout bounds one call to the token endpoint.
const refreshTimeout = 15 * time.Second

// ErrRefreshTokenRejected is returned (wrapped) when the token endpoint rejects
// the refresh token (HTTP 400/401/403, e.g. invalid_grant). The user must log in again.
var ErrRefreshTokenRejected = errors.New("refresh token rejected, please log in again")

// StoredTokens are the device-mode tokens persisted for a workspace.
type StoredTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

// CredentialStore persists device-mode tokens so several processes sharing one
// refresh token (CLI, MCP bridge, SDKs) survive refresh-token rotation.
type CredentialStore interface {
	// Lock takes the cross-process lock and always returns a release func; if
	// the lock cannot be taken in time the caller proceeds unlocked.
	Lock() func()
	// Load returns the tokens stored for workspace, found=false if there are
	// none, or an error if the store cannot be read.
	Load(workspace string) (tokens StoredTokens, found bool, err error)
	// Save writes tokens for a workspace whose stored refresh token is still
	// expectedRefreshToken, and returns an error if it wrote nothing. It is
	// called with the lock held.
	Save(workspace, expectedRefreshToken string, tokens StoredTokens) error
}

// OAuth2RefreshState manages OAuth2 refresh token flow with automatic refresh.
// It handles access tokens that can be refreshed using a refresh token.
type OAuth2RefreshState struct {
	mu      sync.Mutex
	entries sync.Map // map[oauth2RefreshKey]*oauth2RefreshTokenInfo
	store   CredentialStore
	// refreshMu keeps one refresh in flight per process.
	refreshMu sync.Mutex
	// readFromStore holds the (workspace, refresh token) pairs this process read
	// from the store; only those credentials are written back after a refresh.
	readFromStore sync.Map
}

type storedTokenKey struct{ Workspace, RefreshToken string }

// NoteStoredRefreshToken records that refreshToken was read from the
// credential store for workspace, so refreshes of it are persisted there.
func (state *OAuth2RefreshState) NoteStoredRefreshToken(workspace, refreshToken string) {
	if workspace != "" && refreshToken != "" {
		state.readFromStore.Store(storedTokenKey{workspace, refreshToken}, struct{}{})
	}
}

type oauth2RefreshKey struct {
	Workspace    string
	AccessToken  string // Initial access token (used as key)
	RefreshToken string
}

type oauth2RefreshTokenInfo struct {
	AccessToken   string
	RefreshToken  string
	DeviceCode    string
	ExpiresAt     time.Time
	TokenLifetime time.Duration
	mu            sync.Mutex

	// fromStore is true when the tokens came from the credential store; only
	// then are rotated tokens written back. Others stay in memory.
	fromStore bool
	// lastSeenStored is the refresh token this process last read from or wrote
	// to the store. A stored token is adopted only when it differs from this.
	lastSeenStored string
	// rejected is set after the server rejected the refresh token, so later
	// calls fail fast instead of redeeming it again.
	rejected error
}

// refreshTokenResponse represents the response from the refresh token endpoint
type refreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
}

// SetCredentialStore sets where refreshed device-mode tokens are re-read from
// and persisted to. With no store, rotated tokens are kept in memory only.
func (state *OAuth2RefreshState) SetCredentialStore(store CredentialStore) {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.store = store
}

func (state *OAuth2RefreshState) credentialStore() CredentialStore {
	state.mu.Lock()
	defer state.mu.Unlock()
	return state.store
}

// GetToken returns a valid access token, refreshing if necessary
func (state *OAuth2RefreshState) GetToken(cfg *RequestConfig) (string, error) {
	if cfg.AccessToken == "" {
		return "", fmt.Errorf("requestconfig: no access token provided")
	}

	tokenInfo := state.findOrCreate(cfg)

	// Deferred before the lock, so the warnings are reported after the unlock:
	// a warning handler that calls the API asks for a token too.
	var warnings apiwarning.Pending
	defer warnings.Flush()

	tokenInfo.mu.Lock()
	defer tokenInfo.mu.Unlock()

	if needsRefresh(tokenInfo) {
		if err := state.refresh(cfg, tokenInfo, &warnings); err != nil {
			return "", err
		}
	}

	return tokenInfo.AccessToken, nil
}

func (state *OAuth2RefreshState) findOrCreate(cfg *RequestConfig) *oauth2RefreshTokenInfo {
	key := oauth2RefreshKey{
		Workspace:    cfg.Workspace,
		AccessToken:  cfg.AccessToken,
		RefreshToken: cfg.RefreshToken,
	}

	if existing, ok := state.entries.Load(key); ok {
		return existing.(*oauth2RefreshTokenInfo)
	}

	info := &oauth2RefreshTokenInfo{
		RefreshToken: cfg.RefreshToken,
		DeviceCode:   cfg.DeviceCode,
	}
	info.setAccessToken(cfg.AccessToken, 0)

	// Tokens passed in directly (not read from the store) are never written back.
	if _, ok := state.readFromStore.Load(storedTokenKey{cfg.Workspace, cfg.RefreshToken}); ok {
		info.fromStore = true
		info.lastSeenStored = cfg.RefreshToken
	}

	actual, _ := state.entries.LoadOrStore(key, info)
	return actual.(*oauth2RefreshTokenInfo)
}

func (info *oauth2RefreshTokenInfo) setAccessToken(token string, expiresIn int) {
	info.AccessToken = token
	if expTime, iatTime, err := parseJWTExpiration(token); err == nil {
		info.ExpiresAt = expTime
		info.TokenLifetime = expTime.Sub(iatTime)
	} else if expiresIn > 0 {
		info.ExpiresAt = wallNow().Add(time.Duration(expiresIn) * time.Second)
		info.TokenLifetime = time.Duration(expiresIn) * time.Second
	} else {
		info.ExpiresAt = time.Time{}
		info.TokenLifetime = 0
	}
}

// refresh runs read → refresh → write under the process-wide mutex and, for
// store-backed tokens, the cross-process lock.
func (state *OAuth2RefreshState) refresh(cfg *RequestConfig, info *oauth2RefreshTokenInfo, warnings *apiwarning.Pending) error {
	state.refreshMu.Lock()
	defer state.refreshMu.Unlock()

	store := state.credentialStore()
	if !info.fromStore || store == nil || cfg.Workspace == "" {
		if info.rejected != nil {
			return info.rejected
		}
		_, err := state.redeem(cfg, info, warnings)
		return err
	}

	release := store.Lock()
	defer release()

	adopted, err := state.adoptStored(store, cfg.Workspace, info)
	if err != nil {
		// Redeeming without knowing what the store holds could spend a token
		// another process already rotated, which revokes the login.
		return fmt.Errorf("requestconfig: cannot read stored credentials: %w", err)
	}
	if adopted {
		return nil
	}
	if info.rejected != nil {
		return info.rejected
	}

	expected := info.lastSeenStored
	expiresIn, err := state.redeem(cfg, info, warnings)
	if err != nil {
		return err
	}
	saved := StoredTokens{AccessToken: info.AccessToken, RefreshToken: info.RefreshToken, ExpiresIn: expiresIn}
	if err := store.Save(cfg.Workspace, expected, saved); err == nil {
		info.lastSeenStored = info.RefreshToken
	}
	return nil
}

// adoptStored takes tokens another process saved since we last looked. It
// returns true when the adopted access token is fresh enough to skip refreshing.
func (state *OAuth2RefreshState) adoptStored(store CredentialStore, workspace string, info *oauth2RefreshTokenInfo) (bool, error) {
	stored, found, err := store.Load(workspace)
	if err != nil {
		return false, err
	}
	if !found || stored.RefreshToken == "" {
		return false, nil
	}
	if stored.RefreshToken != info.lastSeenStored {
		info.lastSeenStored = stored.RefreshToken
		info.RefreshToken = stored.RefreshToken
		info.rejected = nil
	}
	if stored.RefreshToken != info.RefreshToken || stored.AccessToken == "" || stored.AccessToken == info.AccessToken {
		return false, nil
	}
	candidate := &oauth2RefreshTokenInfo{RefreshToken: stored.RefreshToken}
	candidate.setAccessToken(stored.AccessToken, 0)
	if candidate.ExpiresAt.IsZero() || needsRefresh(candidate) {
		return false, nil
	}
	info.setAccessToken(stored.AccessToken, 0)
	return true, nil
}

// needsRefresh checks if the token should be refreshed.
// It uses a dynamic threshold: refresh when 20% or less of token lifetime remains.
func needsRefresh(info *oauth2RefreshTokenInfo) bool {
	if info.AccessToken == "" {
		return true
	}

	if info.ExpiresAt.IsZero() {
		// Can't determine expiration, don't refresh
		return false
	}

	if info.RefreshToken == "" {
		// No refresh token available
		return false
	}

	// Calculate refresh threshold (20% of token lifetime)
	// For a 30s token: refreshes 6s before expiry
	// For a 2h token: refreshes 24min before expiry
	var refreshThreshold time.Duration
	if info.TokenLifetime > 0 {
		refreshThreshold = time.Duration(float64(info.TokenLifetime) * 0.2)
	} else {
		// Default to 10 seconds if we can't determine lifetime
		refreshThreshold = 10 * time.Second
	}

	timeUntilExpiry := info.ExpiresAt.Sub(wallNow())
	return timeUntilExpiry <= refreshThreshold
}

// parseJWTExpiration extracts exp and iat claims from a JWT token
func parseJWTExpiration(token string) (expTime time.Time, iatTime time.Time, err error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid JWT token format")
	}

	// Decode the claims (second part)
	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("failed to decode JWT claims: %w", err)
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("failed to parse JWT claims: %w", err)
	}

	// Extract exp claim
	if exp, ok := claims["exp"].(float64); ok {
		expTime = time.Unix(int64(exp), 0)
	} else {
		return time.Time{}, time.Time{}, fmt.Errorf("JWT missing exp claim")
	}

	// Extract iat claim
	if iat, ok := claims["iat"].(float64); ok {
		iatTime = time.Unix(int64(iat), 0)
	} else {
		// If no iat, estimate based on expiry (assume 1 hour token)
		iatTime = expTime.Add(-1 * time.Hour)
	}

	return expTime, iatTime, nil
}

// redeem calls the token endpoint and updates info. A rotated refresh token
// (non-empty and different from the one sent) replaces the one in memory.
// redeem trades the refresh token for new tokens. Its caller holds the token
// locks, so the response's warnings go to warnings, reported after the unlock.
func (state *OAuth2RefreshState) redeem(cfg *RequestConfig, info *oauth2RefreshTokenInfo, warnings *apiwarning.Pending) (expiresIn int, err error) {
	if info.RefreshToken == "" {
		return 0, fmt.Errorf("requestconfig: no refresh token available")
	}

	authUrl, err := cfg.tokenURL("oauth/token")
	if err != nil {
		return 0, fmt.Errorf("requestconfig: failed to parse refresh URL: %w", err)
	}

	refreshData := map[string]string{
		"grant_type":    "refresh_token",
		"refresh_token": info.RefreshToken,
		"client_id":     "blaxel",
	}
	if info.DeviceCode != "" {
		refreshData["device_code"] = info.DeviceCode
	}

	jsonData, err := json.Marshal(refreshData)
	if err != nil {
		return 0, fmt.Errorf("requestconfig: failed to marshal refresh data: %w", err)
	}

	// Bounded well under the 30s stale-lock age: this runs holding the config lock.
	ctx := cfg.Context
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, refreshTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, authUrl.String(), strings.NewReader(string(jsonData)))
	if err != nil {
		return 0, fmt.Errorf("requestconfig: failed to create refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	handler := cfg.HTTPClient.Do
	if cfg.CustomHTTPDoer != nil {
		handler = cfg.CustomHTTPDoer.Do
	}

	res, err := handler(req)
	warnings.Add(res)
	if err != nil {
		return 0, fmt.Errorf("requestconfig: refresh token request failed: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return 0, fmt.Errorf("requestconfig: failed to read refresh response: %w", err)
	}

	if res.StatusCode >= 400 {
		if res.StatusCode == 400 || res.StatusCode == 401 || res.StatusCode == 403 {
			info.rejected = fmt.Errorf("requestconfig: authentication failed (HTTP %d): %w: %s\nFor more information on authentication, visit: https://docs.blaxel.ai/sdk-reference/introduction#how-authentication-works", res.StatusCode, ErrRefreshTokenRejected, string(body))
			return 0, info.rejected
		}
		return 0, fmt.Errorf("requestconfig: refresh token request returned status %d: %s", res.StatusCode, string(body))
	}

	var refreshResp refreshTokenResponse
	if err := json.Unmarshal(body, &refreshResp); err != nil {
		return 0, fmt.Errorf("requestconfig: failed to parse refresh response: %w", err)
	}

	if refreshResp.AccessToken == "" {
		return 0, fmt.Errorf("requestconfig: refresh response missing access_token")
	}

	info.setAccessToken(refreshResp.AccessToken, refreshResp.ExpiresIn)
	if refreshResp.RefreshToken != "" && refreshResp.RefreshToken != info.RefreshToken {
		info.RefreshToken = refreshResp.RefreshToken
	}
	info.rejected = nil
	return refreshResp.ExpiresIn, nil
}
