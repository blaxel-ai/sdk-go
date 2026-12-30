package blaxel

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/blaxel-ai/sdk-go/internal/requestconfig"
	"github.com/blaxel-ai/sdk-go/option"
)

const hugeErrorBody = 10 << 20

func limitSandbox(t *testing.T, handler http.HandlerFunc) *SandboxInstance {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := NewClient(option.WithAPIKey("test"))
	return client.Sandboxes.FromSession(SessionWithToken{Name: "test", URL: server.URL, Token: "test"}, option.WithMaxRetries(0))
}

func setResponseCap(t *testing.T, n int64) {
	old := requestconfig.MaxResponseBodyBytes
	requestconfig.MaxResponseBodyBytes = n
	t.Cleanup(func() { requestconfig.MaxResponseBodyBytes = old })
}

func writeHugeError(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(hugeErrorBody))
	w.WriteHeader(status)
	_, _ = w.Write(bytes.Repeat([]byte("x"), hugeErrorBody))
}

func assertTruncated(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
	msg := err.Error()
	if len(msg) > int(requestconfig.MaxErrorBodyBytes)+1024 || !strings.Contains(msg, requestconfig.TruncatedSuffix) {
		t.Fatalf("error message not truncated: %d bytes", len(msg))
	}
}

func TestResponseLimitExecuteErrorBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { writeHugeError(w, 500) }))
	defer server.Close()
	client := NewClient(option.WithAPIKey("test"), option.WithBaseURL(server.URL), option.WithMaxRetries(0))
	var out map[string]any
	err := client.Execute(context.Background(), http.MethodGet, "thing", nil, &out)
	assertAPIErrorBounded(t, err)
}

func assertAPIErrorBounded(t *testing.T, err error) {
	t.Helper()
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T %v", err, err)
	}
	if dump := apiErr.DumpResponse(true); !bytes.HasSuffix(dump, []byte(requestconfig.TruncatedSuffix)) {
		t.Fatalf("DumpResponse = %d bytes, want the truncated body", len(dump))
	}
	kept, _ := io.ReadAll(apiErr.Response.Body)
	if int64(len(kept)) != requestconfig.MaxErrorBodyBytes+int64(len(requestconfig.TruncatedSuffix)) {
		t.Fatalf("error body kept %d bytes", len(kept))
	}
	if len(err.Error()) > int(requestconfig.MaxErrorBodyBytes)+1024 {
		t.Fatalf("error message is %d bytes", len(err.Error()))
	}
}

func TestResponseLimitExecuteJSONBody(t *testing.T) {
	setResponseCap(t, 1<<20)
	size := 2 << 20
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"a":"` + strings.Repeat("x", size) + `"}`))
	}))
	defer server.Close()
	client := NewClient(option.WithAPIKey("test"), option.WithBaseURL(server.URL), option.WithMaxRetries(0))
	var out map[string]any
	if err := client.Execute(context.Background(), http.MethodGet, "thing", nil, &out); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("over cap: err = %v", err)
	}
	size = 1 << 10
	if err := client.Execute(context.Background(), http.MethodGet, "thing", nil, &out); err != nil {
		t.Fatalf("under cap: err = %v", err)
	}
}

func TestResponseLimitRetryAfterIsCapped(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "100000000")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	client := NewClient(option.WithAPIKey("test"), option.WithBaseURL(server.URL), option.WithMaxRetries(1))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var out map[string]any
	if err := client.Execute(ctx, http.MethodGet, "thing", nil, &out); err != nil || calls.Load() != 2 {
		t.Fatalf("err = %v, calls = %d", err, calls.Load())
	}
}

func TestResponseLimitSandboxErrorBodies(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) { writeHugeError(w, 500) })
	ctx := context.Background()
	t.Run("StreamLogs", func(t *testing.T) {
		assertTruncated(t, sandbox.Process.StreamLogs(ctx, "p", ProcessStreamOptions{}).Err())
	})
	t.Run("Watch", func(t *testing.T) {
		assertTruncated(t, sandbox.FS.Watch(ctx, "tmp", func(WatchEvent) {}, nil).Err())
	})
	t.Run("ExecWithStreaming", func(t *testing.T) {
		_, err := sandbox.Process.ExecWithStreaming(ctx, ProcessRequestParam{Command: "true"}, ProcessStreamOptions{})
		assertTruncated(t, err)
	})
	t.Run("ReadBinary", func(t *testing.T) {
		_, err := sandbox.FS.ReadBinary(ctx, "f")
		assertAPIErrorBounded(t, err)
	})
}

func TestResponseLimitExecWithStreamingJSON(t *testing.T) {
	setResponseCap(t, 1<<20)
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"p","logs":"` + strings.Repeat("x", 2<<20) + `"}`))
	})
	_, err := sandbox.Process.ExecWithStreaming(context.Background(), ProcessRequestParam{Command: "true"}, ProcessStreamOptions{})
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("err = %v", err)
	}
}

func TestResponseLimitReadBinaryAndDownload(t *testing.T) {
	setResponseCap(t, 1<<20)
	file := bytes.Repeat([]byte("0123456789abcdef"), (2<<20)/16)
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(file)
	})
	ctx := context.Background()
	if _, err := sandbox.FS.ReadBinary(ctx, "big.bin"); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("ReadBinary err = %v", err)
	}
	local := filepath.Join(t.TempDir(), "big.bin")
	if err := sandbox.FS.Download(ctx, "big.bin", local); err != nil {
		t.Fatalf("Download err = %v", err)
	}
	got, err := os.ReadFile(local)
	if err != nil || !bytes.Equal(got, file) {
		t.Fatalf("downloaded %d bytes, want %d (err %v)", len(got), len(file), err)
	}
}

func TestResponseLimitDownloadErrorKeepsNoFile(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("partial"))
	})
	local := filepath.Join(t.TempDir(), "f")
	if err := sandbox.FS.Download(context.Background(), "f", local); err == nil {
		t.Fatal("expected an error for a cut-off body")
	}
	if _, err := os.Stat(local); !os.IsNotExist(err) {
		t.Fatalf("partial file left behind: %v", err)
	}
}

func TestResponseLimitDownloadKeepsExistingFileOnError(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("partial"))
	})
	dir := t.TempDir()
	local := filepath.Join(dir, "f")
	if err := os.WriteFile(local, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sandbox.FS.Download(context.Background(), "f", local); err == nil {
		t.Fatal("expected an error for a cut-off body")
	}
	got, err := os.ReadFile(local)
	if err != nil || string(got) != "original" {
		t.Fatalf("existing file = %q, %v; want it untouched", got, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("temporary file left behind: %v", entries)
	}
}

func TestResponseLimitDownloadReplacesExistingFile(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("new contents"))
	})
	dir := t.TempDir()
	local := filepath.Join(dir, "f")
	if err := os.WriteFile(local, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sandbox.FS.Download(context.Background(), "f", local); err != nil {
		t.Fatalf("Download err = %v", err)
	}
	got, err := os.ReadFile(local)
	if err != nil || string(got) != "new contents" {
		t.Fatalf("file = %q, %v", got, err)
	}
	if info, _ := os.Stat(local); info.Mode().Perm() != 0600 {
		t.Fatalf("mode = %v, want existing 0600 kept", info.Mode().Perm())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("temporary file left behind: %v", entries)
	}
}

func TestResponseLimitDownloadLongName(t *testing.T) {
	sandbox := limitSandbox(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("contents"))
	})
	local := filepath.Join(t.TempDir(), strings.Repeat("n", 255))
	if err := sandbox.FS.Download(context.Background(), "f", local); err != nil {
		t.Fatalf("Download err = %v", err)
	}
	if got, err := os.ReadFile(local); err != nil || string(got) != "contents" {
		t.Fatalf("file = %q, %v", got, err)
	}
}

func TestResponseLimitCodeInterpreter(t *testing.T) {
	ctx := context.Background()
	interpreter := func(handler http.HandlerFunc) *CodeInterpreter {
		inst := limitSandbox(t, handler)
		return &CodeInterpreter{SandboxInstance: inst, options: inst.options}
	}

	t.Run("RunCodeErrorBody", func(t *testing.T) {
		ci := interpreter(func(w http.ResponseWriter, r *http.Request) { writeHugeError(w, 500) })
		_, err := ci.RunCode(ctx, "1", nil)
		assertTruncated(t, err)
	})
	t.Run("CreateCodeContextErrorBody", func(t *testing.T) {
		ci := interpreter(func(w http.ResponseWriter, r *http.Request) { writeHugeError(w, 500) })
		_, err := ci.CreateCodeContext(ctx, nil)
		assertTruncated(t, err)
	})

	setResponseCap(t, 1<<20)
	t.Run("RunCodeOutput", func(t *testing.T) {
		line := []byte(`{"type":"stdout","text":"` + strings.Repeat("x", 1000) + `"}` + "\n")
		ci := interpreter(func(w http.ResponseWriter, r *http.Request) {
			for i := 0; i < 4000; i++ {
				if _, err := w.Write(line); err != nil {
					return
				}
			}
		})
		if _, err := ci.RunCode(ctx, "1", nil); !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("RunCodeOutputCutRecordDropped", func(t *testing.T) {
		line := []byte(`{"type":"stderr","text":"` + strings.Repeat("x", 1000) + `"}` + "\n")
		ci := interpreter(func(w http.ResponseWriter, r *http.Request) {
			for i := 0; i < 4000; i++ {
				if _, err := w.Write(line); err != nil {
					return
				}
			}
		})
		var stderr int
		opts := &RunCodeOptions{
			OnStdout: func(m OutputMessage) { t.Errorf("cut-off record sent to stdout: %.40q", m.Text) },
			OnStderr: func(OutputMessage) { stderr++ },
		}
		if _, err := ci.RunCode(ctx, "1", opts); !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("err = %v", err)
		}
		if want := int(requestconfig.MaxResponseBodyBytes) / len(line); stderr != want {
			t.Fatalf("stderr records = %d, want %d", stderr, want)
		}
	})
	t.Run("RunCodeOutputUnderCap", func(t *testing.T) {
		ci := interpreter(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"type":"stdout","text":"hi"}` + "\n"))
		})
		execution, err := ci.RunCode(ctx, "1", nil)
		if err != nil || len(execution.Logs.Stdout) != 1 {
			t.Fatalf("execution=%+v err=%v", execution, err)
		}
	})
	t.Run("CreateCodeContextBody", func(t *testing.T) {
		ci := interpreter(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"` + strings.Repeat("x", 2<<20) + `"}`))
		})
		if _, err := ci.CreateCodeContext(ctx, nil); !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("err = %v", err)
		}
	})
}
