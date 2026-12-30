//go:build unix

package blaxel

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestResponseLimitDownloadNewFileHonorsUmask(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("contents"))
	})
	old := syscall.Umask(0o077)
	t.Cleanup(func() { syscall.Umask(old) })
	local := filepath.Join(t.TempDir(), "f")
	if err := sandbox.FS.Download(context.Background(), "f", local); err != nil {
		t.Fatalf("Download err = %v", err)
	}
	info, err := os.Stat(local)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, %v; want 0600 under umask 077", info.Mode().Perm(), err)
	}
}
