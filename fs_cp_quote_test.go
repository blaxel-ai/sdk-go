package blaxel_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestFSCPQuotesPaths(t *testing.T) {
	cases := []struct {
		source, destination, want string
	}{
		{"/tmp/src", "/tmp/dst", `cp -r '/tmp/src' '/tmp/dst'`},
		{"/tmp/src", "/tmp/a; touch /tmp/pwned", `cp -r '/tmp/src' '/tmp/a; touch /tmp/pwned'`},
		{"/tmp/$(id)`id`", "/tmp/x && rm -rf /", "cp -r '/tmp/$(id)`id`' '/tmp/x && rm -rf /'"},
		{"/tmp/it's", "/tmp/a b", `cp -r '/tmp/it'\''s' '/tmp/a b'`},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			var got string
			sandbox := processServer(t, func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Command string `json:"command"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode request: %v", err)
				}
				got = body.Command
				processJSON(w, "completed")
			})
			if err := sandbox.FS.CP(context.Background(), tc.source, tc.destination, sandbox.Process); err != nil {
				t.Fatalf("CP: %v", err)
			}
			if got != tc.want {
				t.Fatalf("command = %q, want %q", got, tc.want)
			}
		})
	}
}
