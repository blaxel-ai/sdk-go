package blaxel

import "testing"

// bl login stores the Baseten token beside the session; every rewrite of the
// config (refresh, workspace switch) must keep it.
func TestWriteConfigKeepsTheBasetenAccessToken(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	err := WriteConfig(Config{
		Context: ContextConfig{Workspace: "acme"},
		Workspaces: []WorkspaceConfig{{
			Name:        "acme",
			Credentials: Credentials{AccessToken: "bl-jwt", RefreshToken: "rt", BasetenAccessToken: "baseten-jwt"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	creds, err := LoadCredentials("acme")
	if err != nil {
		t.Fatal(err)
	}
	if creds.BasetenAccessToken != "baseten-jwt" || creds.AccessToken != "bl-jwt" {
		t.Fatalf("credentials after rewrite = %+v, want the Baseten token kept", creds)
	}
}
