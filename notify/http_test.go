package notify

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// This file covers HTTP-layer error classification in doJSON.
//
// Why test separately: each channel adapter only handles its platform's business error codes (DingTalk errcode,
// Feishu code, Telegram ok field), while **HTTP-layer** classification is handled uniformly by doJSON.
// They are two independent lines of defense. Without this, a relay gateway returning 503 would be treated as
// a permanent failure and give up immediately, while a 403 would be treated as retryable and back off three times for nothing.

func replyServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestDoJSONClassifiesHTTPStatus(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		permanent bool
	}{
		{"200 success is not an error", 200, false},
		{"429 rate limit is retryable", 429, false},
		{"408 request timeout is retryable", 408, false},
		{"500 server error is retryable", 500, false},
		{"502 bad gateway is retryable", 502, false},
		{"503 service unavailable is retryable", 503, false},
		{"400 bad request is permanent failure", 400, true},
		{"401 unauthorized is permanent failure", 401, true},
		{"403 forbidden is permanent failure", 403, true},
		{"404 not found is permanent failure", 404, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := replyServer(t, tc.status, `{"detail":"upstream says no"}`)
			_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
			if tc.status < 300 {
				if err != nil {
					t.Fatalf("2xx should not return an error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("non-2xx should return an error")
			}
			if got := IsPermanent(err); got != tc.permanent {
				t.Fatalf("HTTP %d permanent classification mismatch: expected %v, got %v (%v)",
					tc.status, tc.permanent, got, err)
			}
			// The status code must appear in the error; otherwise users cannot tell whether their config is wrong or the upstream is down.
			// Assert on the numeric code rather than Go's StatusText so assertions stay independent of message phrasing.
			if !strings.Contains(err.Error(), strconv.Itoa(tc.status)) {
				t.Errorf("error message should include HTTP status code %d, got %v", tc.status, err)
			}
		})
	}
}

// TestDoJSONIncludesResponseSnippet covers snippet: the upstream error description must be preserved,
// otherwise the user only knows "it failed" without knowing why the peer rejected it.
func TestDoJSONIncludesResponseSnippet(t *testing.T) {
	srv := replyServer(t, 400, `{"error":"invalid webhook token"}`)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "invalid webhook token") {
		t.Errorf("error message should include upstream description, got %v", err)
	}
}

// TestDoJSONSnippetIsSingleLineAndBounded enforces the shape of snippet:
// upstream responses go directly into the last_error column and frontend tables; multiline or huge text breaks layout and payloads.
func TestDoJSONSnippetIsSingleLineAndBounded(t *testing.T) {
	// Response containing newlines, tabs, and 5000 characters of long content.
	long := strings.Repeat("x", 5000)
	srv := replyServer(t, 500, "line1\nline2\r\n\tline3 "+long)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if strings.ContainsAny(msg, "\r\n\t") {
		t.Errorf("error message should be collapsed into a single line, got %q", msg)
	}
	// Snippet cap is 200 chars + fixed prefix, so total length must be far smaller than the raw response.
	if len(msg) > 400 {
		t.Errorf("error message too long (%d bytes), should be truncated by snippet: %q", len(msg), msg)
	}
}

// TestDoJSONRejectsOversizedResponse verifies bounded reads: when an aberrant peer returns huge content,
// we must not read the entire response into memory (each delivery history row stores a copy of last_error).
func TestDoJSONRejectsOversizedResponse(t *testing.T) {
	huge := strings.Repeat("A", 1<<20) // 1 MiB
	srv := replyServer(t, 400, huge)
	_, err := doJSON(context.Background(), "GET", srv.URL, nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if len(err.Error()) > 400 {
		t.Errorf("oversized response should be bounded on read and truncated, error message length %d", len(err.Error()))
	}
}
