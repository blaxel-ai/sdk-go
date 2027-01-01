package mcp

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func newWebSocketServer(t *testing.T, payloads ...[]byte) string {
	t.Helper()
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for _, p := range payloads {
			if err := conn.WriteMessage(websocket.TextMessage, p); err != nil {
				return
			}
		}
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	}))
	t.Cleanup(srv.Close)
	return "ws" + strings.TrimPrefix(srv.URL, "http")
}

// TestWebSocketTransportRejectsOversizedMessage checks that a server frame
// larger than the transport's read limit fails Read instead of being buffered.
func TestWebSocketTransportRejectsOversizedMessage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit int64
	}{
		{"default limit", 0},
		{"custom limit", 1024},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.limit
			if want <= 0 {
				want = DefaultWebSocketMaxMessageSize
			}
			oversized := bytes.Repeat([]byte("a"), int(want)+1)
			url := newWebSocketServer(t, oversized)

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			transport := NewWebSocketTransport(url, nil)
			transport.MaxMessageSize = tc.limit
			conn, err := transport.Connect(ctx)
			if err != nil {
				t.Fatalf("connect: %v", err)
			}
			defer conn.Close()

			_, err = conn.Read(ctx)
			if !errors.Is(err, websocket.ErrReadLimit) {
				t.Fatalf("Read error = %v, want websocket.ErrReadLimit", err)
			}
		})
	}
}

// TestWebSocketTransportReadsMessageWithinLimit checks that messages under the
// limit are still decoded.
func TestWebSocketTransportReadsMessageWithinLimit(t *testing.T) {
	url := newWebSocketServer(t, []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	transport := NewWebSocketTransport(url, nil)
	transport.MaxMessageSize = 1024
	conn, err := transport.Connect(ctx)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close()

	if _, err := conn.Read(ctx); err != nil {
		t.Fatalf("Read: %v", err)
	}
}
