package blaxel_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	blaxel "github.com/blaxel-ai/sdk-go"
	"github.com/blaxel-ai/sdk-go/option"
)

const testRunHost = "run.example"

func newRunPathTestClient(t *testing.T, runPaths *[]string) *blaxel.Client {
	t.Helper()
	client := blaxel.NewClient(
		option.WithAPIKey("My API Key"),
		option.WithBaseURL("https://api.example/v0"),
		option.WithMaxRetries(0),
		option.WithHTTPClient(&http.Client{
			Transport: &closureTransport{
				fn: func(req *http.Request) (*http.Response, error) {
					if req.URL.Host != testRunHost {
						return jsonResponse(http.StatusNotFound, `{}`), nil
					}
					*runPaths = append(*runPaths, req.URL.EscapedPath())
					return jsonResponse(http.StatusOK, `{}`), nil
				},
			},
		}),
	)
	// NewClient resets the environment URLs, so override the run URL afterwards.
	previous := blaxel.GetRunURL()
	blaxel.SetRunURL("https://" + testRunHost)
	t.Cleanup(func() { blaxel.SetRunURL(previous) })
	return &client
}

func TestRunEscapesWorkspaceAndResourceName(t *testing.T) {
	tests := []struct {
		name, workspace, resourceName, path, want string
	}{
		{"plain names", "acme", "my-agent", "invoke", "/acme/agents/my-agent/invoke"},
		{"traversal in resource name", "acme", "a/../../b", "", "/acme/agents/a%2F..%2F..%2Fb/"},
		{"traversal in resource name with path", "acme", "x/../../agents/tenant-bob", "invoke", "/acme/agents/x%2F..%2F..%2Fagents%2Ftenant-bob/invoke"},
		{"traversal in workspace", "acme/../other", "b", "", "/acme%2F..%2Fother/agents/b/"},
		{"query and fragment", "acme", "a?x=1#f", "", "/acme/agents/a%3Fx=1%23f/"},
	}
	for _, tt := range tests {
		for _, withMetadata := range []bool{false, true} {
			name := tt.name
			if withMetadata {
				name = "RunWithMetadata/" + name
			}
			t.Run(name, func(t *testing.T) {
				var paths []string
				client := newRunPathTestClient(t, &paths)
				run := client.Run
				if withMetadata {
					run = client.RunWithMetadata
				}
				resp, err := run(context.Background(), tt.workspace, "agent", tt.resourceName, http.MethodPost, tt.path, nil)
				if err != nil {
					t.Fatalf("run returned error: %v", err)
				}
				resp.Body.Close()
				if strings.Join(paths, ",") != tt.want {
					t.Fatalf("run request paths = %q, want %q", paths, tt.want)
				}
			})
		}
	}
}

func TestRunRejectsDotNames(t *testing.T) {
	tests := []struct{ workspace, resourceType, resourceName string }{
		{"acme", "agent", ".."},
		{"acme", "agent", "."},
		{"..", "agent", "agent"},
		{".", "agent", "agent"},
		{"acme", "..", "agent"},
		{"acme", ".", "agent"},
	}
	for _, tt := range tests {
		for _, withMetadata := range []bool{false, true} {
			var paths []string
			client := newRunPathTestClient(t, &paths)
			run := client.Run
			if withMetadata {
				run = client.RunWithMetadata
			}
			if _, err := run(context.Background(), tt.workspace, tt.resourceType, tt.resourceName, http.MethodGet, "", nil); err == nil {
				t.Fatalf("run(%q, %q, %q, withMetadata=%v) returned no error", tt.workspace, tt.resourceType, tt.resourceName, withMetadata)
			}
			if len(paths) != 0 {
				t.Fatalf("run(%q, %q, %q, withMetadata=%v) sent requests to %q", tt.workspace, tt.resourceType, tt.resourceName, withMetadata, paths)
			}
		}
	}
}

func TestBuildURLsEscapePathSegments(t *testing.T) {
	previous := blaxel.GetRunURL()
	blaxel.SetRunURL("https://" + testRunHost)
	t.Cleanup(func() { blaxel.SetRunURL(previous) })

	tests := []struct{ got, want string }{
		{blaxel.BuildSandboxURL("acme", "my-sandbox"), "https://run.example/acme/sandboxes/my-sandbox"},
		{blaxel.BuildSandboxURL("w", "a/../b"), "https://run.example/w/sandboxes/a%2F..%2Fb"},
		{blaxel.BuildSandboxURL("acme/../other", ".."), "https://run.example/acme%2F..%2Fother/sandboxes/%2E%2E"},
		{blaxel.BuildSandboxURL(".", "a?b#c"), "https://run.example/%2E/sandboxes/a%3Fb%23c"},
		{blaxel.BuildResourceURL("acme", "agents", "my-agent"), "https://run.example/acme/agents/my-agent"},
		{blaxel.BuildResourceURL("acme", "agents/../sandboxes", "x/../../other/agents/y"), "https://run.example/acme/agents%2F..%2Fsandboxes/x%2F..%2F..%2Fother%2Fagents%2Fy"},
		{blaxel.BuildResourceURL("acme", "..", "."), "https://run.example/acme/%2E%2E/%2E"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("got %q, want %q", tt.got, tt.want)
		}
	}
}
