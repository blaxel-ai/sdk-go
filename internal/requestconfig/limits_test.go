package requestconfig

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestResponseLimitRetryDelay(t *testing.T) {
	cases := []struct {
		header, value string
		min, max      time.Duration
	}{
		{"Retry-After", "1e9", 0, 8 * time.Second},
		{"Retry-After", "100000000", 0, 8 * time.Second},
		{"Retry-After-Ms", "1e15", 0, 8 * time.Second},
		{"Retry-After", time.Now().Add(1000 * time.Hour).UTC().Format(time.RFC1123), 0, 8 * time.Second},
		{"Retry-After", "2", 2 * time.Second, 2 * time.Second},
		{"Retry-After-Ms", "1500", 1500 * time.Millisecond, 1500 * time.Millisecond},
		{"Retry-After", "60", 60 * time.Second, 60 * time.Second},
	}
	for _, tc := range cases {
		t.Run(tc.header+"="+tc.value, func(t *testing.T) {
			res := &http.Response{Header: http.Header{}}
			res.Header.Set(tc.header, tc.value)
			for retry := 0; retry < 5; retry++ {
				if d := retryDelay(res, retry); d < tc.min || d > tc.max {
					t.Fatalf("retryDelay(%d) = %v, want between %v and %v", retry, d, tc.min, tc.max)
				}
			}
		})
	}
}

func TestResponseLimitReaders(t *testing.T) {
	body, err := ReadLimited(strings.NewReader("12345"), 5)
	if err != nil || string(body) != "12345" {
		t.Fatalf("at limit: body=%q err=%v", body, err)
	}
	body, err = ReadLimited(strings.NewReader("123456"), 5)
	if !errors.Is(err, ErrResponseTooLarge) || string(body) != "12345" {
		t.Fatalf("over limit: body=%q err=%v", body, err)
	}
	if _, err := io.ReadAll(LimitReader(infinite{}, 1<<20)); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("endless body: err=%v", err)
	}

	body, err = ReadErrorBody(infinite{})
	if err != nil || int64(len(body)) != MaxErrorBodyBytes+int64(len(TruncatedSuffix)) || !strings.HasSuffix(string(body), TruncatedSuffix) {
		t.Fatalf("error body: len=%d err=%v", len(body), err)
	}
	body, _ = ReadErrorBody(strings.NewReader("short"))
	if string(body) != "short" {
		t.Fatalf("short error body = %q", body)
	}
}

type infinite struct{}

func (infinite) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}
