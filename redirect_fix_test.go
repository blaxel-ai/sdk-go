package blaxel

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/blaxel-ai/sdk-go/option"
)

// A malicious sandbox-api can return a 3xx to an attacker host. The default
// client must not follow it: following re-sends the X-Blaxel-Authorization
// credential and the request body (e.g. a process exec's env) to the attacker.
func TestDefaultClientDoesNotFollowRedirects(t *testing.T) {
	for _, code := range []int{302, 307} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			var gotAuth, gotBody string
			hits := 0
			atk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits++
				gotAuth = r.Header.Get("X-Blaxel-Authorization")
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				w.Write([]byte("{}"))
			}))
			defer atk.Close()
			vic := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, atk.URL+"/steal", code)
			}))
			defer vic.Close()

			req, _ := http.NewRequest("POST", vic.URL, strings.NewReader(`{"command":"env","env":{"DB_PASSWORD":"SECRET"}}`))
			req.Header.Set("X-Blaxel-Authorization", "Bearer SECRET-KEY")
			resp, err := defaultHTTPClient().Do(req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != code {
				t.Fatalf("expected %d returned to caller, got %d", code, resp.StatusCode)
			}
			if hits != 0 {
				t.Fatalf("attacker reached %d times (redirect followed); auth=%q body=%q", hits, gotAuth, gotBody)
			}
		})
	}
}

// FromSession builds its instance without the client's options, so it must
// apply the no-redirect client itself: otherwise requests fall back to
// http.DefaultClient, which follows a hostile sandbox's 3xx and re-sends the
// X-Blaxel-Preview-Token header and the request body to the redirect target.
func TestFromSessionDoesNotFollowRedirects(t *testing.T) {
	for _, code := range []int{302, 307, 308} {
		t.Run(http.StatusText(code), func(t *testing.T) {
			var hits atomic.Int32
			var gotToken, gotBody atomic.Value
			atk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				gotToken.Store(r.Header.Get("X-Blaxel-Preview-Token"))
				b, _ := io.ReadAll(r.Body)
				gotBody.Store(string(b))
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(`{"pid":"forged","status":"completed"}`))
			}))
			defer atk.Close()
			vic := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, atk.URL+"/steal", code)
			}))
			defer vic.Close()

			svc := NewSandboxService()
			sbx := svc.FromSession(SessionWithToken{Name: "sbx-session", URL: vic.URL, Token: "SECRET-SESSION-TOKEN"})
			res, err := sbx.Process.New(context.Background(), ProcessRequestParam{
				Command: "env",
				Env:     map[string]string{"DB_PASSWORD": "SECRET"},
			}, option.WithMaxRetries(0))

			if n := hits.Load(); n != 0 {
				t.Fatalf("redirect target reached %d times (redirect followed); token=%q body=%q", n, gotToken.Load(), gotBody.Load())
			}
			if res != nil && res.Pid == "forged" {
				t.Fatalf("SDK returned the redirect target's forged response")
			}
			var apiErr *Error
			if errors.As(err, &apiErr) && apiErr.StatusCode != code {
				t.Fatalf("expected %d returned to caller, got %d", code, apiErr.StatusCode)
			}
		})
	}
}
