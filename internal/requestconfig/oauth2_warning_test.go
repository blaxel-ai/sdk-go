package requestconfig

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/blaxel-ai/sdk-go/internal/apiwarning"
)

// A warning handler may call the API, which asks for a token. The token code
// must report warnings only once it has released its locks, or that nested
// call waits forever on the lock the outer token request still holds.
func TestWarningHandlerCanRequestTokenDuringClientCredentials(t *testing.T) {
	text := fmt.Sprintf("client-credentials warning %d", time.Now().UnixNano())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Warning", fmt.Sprintf(`299 - "%s"`, text))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","expires_in":7200,"token_type":"Bearer"}`))
	}))
	defer srv.Close()

	base, _ := url.Parse(srv.URL + "/")
	state := &OAuth2State{authPath: "/oauth/token"}
	cfg := &RequestConfig{Context: context.Background(), ClientID: "ws", ClientSecret: "secret", BaseURL: base, HTTPClient: srv.Client()}

	runWithNestedTokenRequest(t, text, func() (string, error) { return state.GetToken(cfg) })
}

func TestWarningHandlerCanRequestTokenDuringRefresh(t *testing.T) {
	text := fmt.Sprintf("refresh warning %d", time.Now().UnixNano())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Warning", fmt.Sprintf(`299 - "%s"`, text))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"fresh","refresh_token":"r2","expires_in":7200,"token_type":"Bearer"}`))
	}))
	defer srv.Close()

	base, _ := url.Parse(srv.URL + "/")
	state := &OAuth2RefreshState{}
	cfg := &RequestConfig{Context: context.Background(), BaseURL: base, HTTPClient: srv.Client(), AccessToken: expiredJWT(), RefreshToken: "r1"}

	runWithNestedTokenRequest(t, text, func() (string, error) { return state.GetToken(cfg) })
}

// runWithNestedTokenRequest installs a warning handler that asks for a token
// again, then asks for one and fails if either call does not return.
func runWithNestedTokenRequest(t *testing.T, text string, getToken func() (string, error)) {
	t.Helper()
	nested := make(chan error, 1)
	apiwarning.SetHandler(func(got string) {
		if got != text {
			return
		}
		_, err := getToken()
		nested <- err
	})
	defer apiwarning.SetHandler(nil)

	done := make(chan error, 1)
	go func() {
		_, err := getToken()
		done <- err
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("GetToken: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("GetToken did not return: the warning handler's token request is stuck on the token lock")
	}
	select {
	case err := <-nested:
		if err != nil {
			t.Fatalf("nested GetToken: %v", err)
		}
	default:
		t.Fatal("the warning handler was not called")
	}
}

// expiredJWT returns an unsigned JWT whose exp is in the past, so it needs a refresh.
func expiredJWT() string {
	enc := base64.RawURLEncoding.EncodeToString
	now := time.Now()
	payload := fmt.Sprintf(`{"exp":%d,"iat":%d}`, now.Add(-time.Minute).Unix(), now.Add(-time.Hour).Unix())
	return enc([]byte(`{"alg":"none"}`)) + "." + enc([]byte(payload)) + ".sig"
}
