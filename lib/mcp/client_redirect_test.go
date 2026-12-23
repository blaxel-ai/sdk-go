package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"
)

// TestHTTPStreamClientDropsAuthHeadersOnCrossOriginRedirect checks that a
// redirect from the MCP server to another origin does not carry the caller's
// auth headers to that origin.
func TestHTTPStreamClientDropsAuthHeadersOnCrossOriginRedirect(t *testing.T) {
	var (
		mu       sync.Mutex
		hits     int
		leaked   []string
		accepted string
	)
	attacker := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		for _, h := range []string{"Authorization", "X-Blaxel-Authorization", "X-Blaxel-Workspace"} {
			if v := r.Header.Get(h); v != "" {
				leaked = append(leaked, h)
			}
		}
		accepted = r.Header.Get("Accept")
		mu.Unlock()
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	t.Cleanup(attacker.Close)

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, attacker.URL+"/mcp", http.StatusTemporaryRedirect)
	}))
	t.Cleanup(redirector.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := createHTTPStreamClient(ctx, redirector.URL, map[string]string{
		"Authorization":          "Bearer secret-token",
		"X-Blaxel-Authorization": "Bearer secret-token",
		"X-Blaxel-Workspace":     "acme",
	})
	if err == nil {
		_ = client.Close()
		t.Fatal("expected connect to fail against non-MCP redirect target")
	}

	mu.Lock()
	defer mu.Unlock()
	if hits == 0 {
		t.Fatal("redirect target was never reached; test does not exercise the redirect path")
	}
	if len(leaked) > 0 {
		t.Fatalf("auth headers %v were sent to a cross-origin redirect target", leaked)
	}
	if accepted == "" {
		t.Fatal("Accept header should still be set on every request")
	}
}

func TestHeaderTransportOnlyAddsHeadersForOrigin(t *testing.T) {
	origin, _ := url.Parse("https://Run.Blaxel.ai/ws/functions/f/mcp")
	tr := &headerTransport{
		base: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Header: r.Header, Body: http.NoBody, Request: r}, nil
		}),
		headers: map[string]string{"Authorization": "Bearer secret-token"},
		origin:  originOf(origin),
	}

	cases := map[string]bool{
		"https://run.blaxel.ai/ws/functions/f/mcp":  true,
		"https://run.blaxel.ai:443/other":           true,
		"http://run.blaxel.ai/ws/functions/f/mcp":   false,
		"https://run.blaxel.ai:8443/mcp":            false,
		"https://mallory.example/mcp":               false,
		"https://run.blaxel.ai.mallory.example/mcp": false,
	}
	for target, want := range cases {
		req, _ := http.NewRequest(http.MethodPost, target, nil)
		resp, err := tr.RoundTrip(req)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if got := resp.Header.Get("Authorization") != ""; got != want {
			t.Errorf("%s: Authorization sent = %v, want %v", target, got, want)
		}
	}
}

func TestOriginOfDoesNotFoldUnicodeHostnames(t *testing.T) {
	ascii, _ := url.Parse("https://key.example/mcp")
	kelvin, _ := url.Parse("https://\u212Aey.example/mcp")
	if originOf(ascii) == originOf(kelvin) {
		t.Fatalf("%q and %q must not be treated as the same origin", ascii.Host, kelvin.Host)
	}
	upper, _ := url.Parse("https://KEY.example/mcp")
	if originOf(ascii) != originOf(upper) {
		t.Fatal("ASCII hostnames must compare case-insensitively")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
