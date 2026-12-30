//go:build unix

package blaxel

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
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

func TestResponseLimitDownloadFollowsSymlink(t *testing.T) {
	fail := false
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		if fail {
			w.Header().Set("Content-Length", "100")
			_, _ = w.Write([]byte("partial"))
			return
		}
		_, _ = w.Write([]byte("new contents"))
	})
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "sub", "data")
	if err := os.WriteFile(target, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	mid := filepath.Join(dir, "mid")
	link := filepath.Join(dir, "link")
	if err := os.Symlink(filepath.Join("sub", "data"), mid); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(mid, link); err != nil {
		t.Fatal(err)
	}

	fail = true
	if err := sandbox.FS.Download(context.Background(), "f", link); err == nil {
		t.Fatal("interrupted Download err = nil")
	}
	if got, _ := os.ReadFile(target); string(got) != "original" {
		t.Fatalf("target after failed Download = %q, want original", got)
	}

	fail = false
	if err := sandbox.FS.Download(context.Background(), "f", link); err != nil {
		t.Fatalf("Download err = %v", err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link was replaced: %v, %v", info.Mode(), err)
	}
	if got, _ := os.ReadFile(target); string(got) != "new contents" {
		t.Fatalf("target = %q, want new contents", got)
	}
	if info, _ := os.Stat(target); info.Mode().Perm() != 0o600 {
		t.Fatalf("target mode = %v, want 0600 kept", info.Mode().Perm())
	}
	for _, d := range []string{dir, filepath.Join(dir, "sub")} {
		entries, _ := os.ReadDir(d)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".download-") {
				t.Fatalf("temporary file left behind in %s: %s", d, e.Name())
			}
		}
	}
}

func TestResponseLimitDownloadDanglingSymlink(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("contents"))
	})
	dir := t.TempDir()
	target := filepath.Join(dir, "data")
	link := filepath.Join(dir, "link")
	if err := os.Symlink("data", link); err != nil {
		t.Fatal(err)
	}
	if err := sandbox.FS.Download(context.Background(), "f", link); err != nil {
		t.Fatalf("Download err = %v", err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link was replaced: %v, %v", info.Mode(), err)
	}
	if got, _ := os.ReadFile(target); string(got) != "contents" {
		t.Fatalf("target = %q, want contents", got)
	}
}

func TestResponseLimitDownloadSymlinkDotDotThroughDirLink(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("new contents"))
	})
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "real", "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "real", "x")
	decoy := filepath.Join(dir, "x")
	for _, f := range []string{target, decoy} {
		if err := os.WriteFile(f, []byte("original"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join("real", "sub"), filepath.Join(dir, "dirlink")); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink("dirlink/../x", link); err != nil {
		t.Fatal(err)
	}
	if err := sandbox.FS.Download(context.Background(), "f", link); err != nil {
		t.Fatalf("Download err = %v", err)
	}
	if got, _ := os.ReadFile(target); string(got) != "new contents" {
		t.Fatalf("target = %q, want new contents", got)
	}
	if got, _ := os.ReadFile(decoy); string(got) != "original" {
		t.Fatalf("decoy = %q, want it untouched", got)
	}
}

func TestResponseLimitDownloadNamedPipe(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("contents"))
	})
	dir := t.TempDir()
	fifo := filepath.Join(dir, "fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink("fifo", link); err != nil {
		t.Fatal(err)
	}
	read := make(chan string, 1)
	go func() {
		f, err := os.Open(fifo)
		if err != nil {
			read <- err.Error()
			return
		}
		defer f.Close()
		b, _ := io.ReadAll(f)
		read <- string(b)
	}()
	if err := sandbox.FS.Download(context.Background(), "f", link); err != nil {
		t.Fatalf("Download err = %v", err)
	}
	if info, err := os.Lstat(fifo); err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		t.Fatalf("named pipe was replaced: %v, %v", info.Mode(), err)
	}
	select {
	case got := <-read:
		if got != "contents" {
			t.Fatalf("pipe read %q, want contents", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("nothing was written to the pipe")
	}
}
