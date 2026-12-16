package notify

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// This file covers two related hardening guarantees:
//   1. Delivery targets must not turn the server into an SSRF pivot against internal networks / cloud metadata.
//   2. URL validation error messages must never leak credentials embedded in the URL.
//
// Test environment note: many tests in this package use fake httptest receivers on 127.0.0.1,
// which the dial guard blocks by default. TestMain therefore enables AllowLocalTargetsEnv globally,
// and each SSRF test below explicitly clears it to assert the **default-deny** behavior.

func TestMain(m *testing.M) {
	// Allow regular tests to reach local fake receivers; SSRF tests clear this temporarily.
	_ = os.Setenv(AllowLocalTargetsEnv, "1")
	os.Exit(m.Run())
}

// TestDialGuardRejectsLoopbackByDefault is the core SSRF protection assertion:
// under default configuration, deliveries to loopback addresses must be rejected at the **connection layer**.
func TestDialGuardRejectsLoopbackByDefault(t *testing.T) {
	var hit bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hit = true
		_, _ = io.WriteString(w, `{"errcode":0}`)
	}))
	defer srv.Close()

	t.Setenv(AllowLocalTargetsEnv, "") // Close the escape hatch = default behavior
	_, err := (dingTalkChannel{}).Send(context.Background(),
		map[string]any{"webhook": srv.URL + "/robot/send"}, Message{Items: []Item{{Severity: "high"}}})
	if err == nil {
		t.Fatal("delivery to loopback address should be disallowed by default")
	}
	if hit {
		t.Fatal("request reached the local server--dial guard did not take effect")
	}
	// Error message should guide the user on how to opt in (local SMTP relay is a valid setup).
	if !strings.Contains(err.Error(), AllowLocalTargetsEnv) {
		t.Errorf("rejection error should explain how to opt in explicitly: %v", err)
	}
}

// TestDialGuardAllowsLoopbackWhenOptedIn is the inverse test: once explicitly enabled, loopback
// must work so legitimate deployments like local postfix / internal relays are not broken.
func TestDialGuardAllowsLoopbackWhenOptedIn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"errcode":0,"errmsg":"ok"}`)
	}))
	defer srv.Close()

	t.Setenv(AllowLocalTargetsEnv, "1")
	if _, err := (dingTalkChannel{}).Send(context.Background(),
		map[string]any{"webhook": srv.URL + "/robot/send"}, Message{Items: []Item{{Severity: "high"}}}); err != nil {
		t.Fatalf("delivery should succeed when explicitly opted in: %v", err)
	}
}

func TestIsBlockedDialIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "127.1.2.3", "::1",
		"169.254.169.254", // Cloud metadata endpoint--the primary reason this function exists
		"169.254.1.1", "fe80::1",
		"0.0.0.0", "::",
		"224.0.0.1", "ff02::1",
		"::ffff:127.0.0.1", // IPv4-mapped form must be unmapped before checking, otherwise it's a bypass
		"",
	}
	for _, s := range blocked {
		if !isBlockedDialIP(net.ParseIP(s)) {
			t.Errorf("%s should be blocked", s)
		}
	}
	// RFC1918 private networks are **deliberately allowed**: self-hosted internal Mattermost / SMTP
	// relays are common legitimate setups. This assertion locks in that tradeoff--if someone later
	// adds private-network blocking casually, this test fails to force a conscious decision
	// (instead of silently breaking existing deployments).
	allowed := []string{"10.0.0.5", "172.16.3.4", "192.168.1.10", "8.8.8.8", "2606:4700::1111"}
	for _, s := range allowed {
		if isBlockedDialIP(net.ParseIP(s)) {
			t.Errorf("%s should be allowed (private networks are common valid delivery targets)", s)
		}
	}
}

// TestValidateHTTPURLRejectsLiteralPrivateTargets covers preflight validation during configuration:
// literal disallowed IPs should be rejected when saving rather than failing on the first delivery.
func TestValidateHTTPURLRejectsLiteralPrivateTargets(t *testing.T) {
	t.Setenv(AllowLocalTargetsEnv, "")
	for _, raw := range []string{
		"http://127.0.0.1:8080/hook",
		"http://169.254.169.254/latest/meta-data/",
		"http://[::1]:8080/hook",
	} {
		if err := validateHTTPURL(raw); err == nil {
			t.Errorf("%s should be rejected during config validation", raw)
		}
	}
	// Public and RFC1918 private addresses pass as usual (private networks are handled at dial time and allowed).
	for _, raw := range []string{"https://oapi.dingtalk.com/robot/send", "http://10.0.0.9/hook"} {
		if err := validateHTTPURL(raw); err != nil {
			t.Errorf("%s should pass validation: %v", raw, err)
		}
	}
}

// TestValidateHTTPURLErrorNeverLeaksCredentials covers a branch missed in the previous round, caught by audit.
//
// When url.Parse **fails**, it returns a *url.Error whose Error() includes the full raw URL.
// Previously only http.Client.Do errors were redacted and this path was missed; meanwhile the
// "permanent failure path" cases added back then (file://, gopher://, ftp://) all parsed
// successfully via url.Parse and hit the scheme check instead, giving false confidence.
func TestValidateHTTPURLErrorNeverLeaksCredentials(t *testing.T) {
	cases := []string{
		"http://127.0.0.1/%zz?access_token=" + leakProbeToken,         // Invalid percent-encoding
		"https://a.example.com:port/x?access_token=" + leakProbeToken, // Non-numeric port
		"http://[::1?access_token=" + leakProbeToken,                  // Unmatched bracket
	}
	for _, raw := range cases {
		// First confirm this input **actually** makes url.Parse fail; otherwise the test could
		// silently take a different branch (the source of the previous false guarantee).
		if _, err := url.Parse(raw); err == nil {
			t.Errorf("%q should have failed to parse; otherwise this case does not cover the target branch", raw)
			continue
		}
		err := validateHTTPURL(raw)
		if err == nil {
			t.Errorf("%q should fail validation", raw)
			continue
		}
		assertNoSecret(t, err.Error(), leakProbeToken)
	}
	// Confirm channel-level wrapping does not leak the URL either.
	t.Setenv(AllowLocalTargetsEnv, "")
	err := (dingTalkChannel{}).Validate(map[string]any{"webhook": cases[0]})
	if err == nil {
		t.Fatal("invalid URL should fail validation")
	}
	assertNoSecret(t, err.Error(), leakProbeToken)
}

// TestEmailDialGuardRejectsLoopbackByDefault covers the dial guard for the SMTP channel.
//
// The email channel previously used a bare net.Dialer, leaving the sole gap in SSRF protection:
// setting host to 169.254.169.254 or 127.0.0.1 could connect directly, and when smtp.NewClient
// failed handshake it wrapped the peer's response line into the error, echoed via last_error in
// the delivery history API--the exact semi-blind read primitive closed on other channels;
// timing differences between "connection refused vs timeout" could also probe ports.
//
// This package's TestMain enables AllowLocalTargetsEnv globally (many tests use fake receivers
// on 127.0.0.1), so this test must clear it explicitly--otherwise it would pass regardless of
// whether the guard exists, which is why the gap was previously undetected.
func TestEmailDialGuardRejectsLoopbackByDefault(t *testing.T) {
	f := newFakeSMTP(t)
	cfg := emailCfg(t, f, nil)

	t.Setenv(AllowLocalTargetsEnv, "") // Close the escape hatch = default behavior
	_, err := (emailChannel{}).Send(context.Background(), cfg, singleMsg())
	if err == nil {
		t.Fatal("sending email to loopback address should be disallowed by default")
	}
	// No connection should be established at all: the guard blocks in the Control hook before EHLO can be sent.
	if f.sawCommand("EHLO") || f.sawCommand("HELO") {
		t.Fatal("SMTP session was established--dial guard did not take effect")
	}
	// Error message should guide the user on how to opt in (local postfix relay is a valid setup).
	if !strings.Contains(err.Error(), AllowLocalTargetsEnv) {
		t.Errorf("rejection error should explain how to opt in explicitly: %v", err)
	}
}

// TestEmailDialGuardAllowsLoopbackWhenOptedIn is the paired inverse test: once explicitly enabled,
// delivery must succeed. Self-hosted internal SMTP / local relays are common deployments, so the guard
// must not block them unconditionally.
func TestEmailDialGuardAllowsLoopbackWhenOptedIn(t *testing.T) {
	f := newFakeSMTP(t)
	cfg := emailCfg(t, f, nil)

	t.Setenv(AllowLocalTargetsEnv, "1")
	if _, err := (emailChannel{}).Send(context.Background(), cfg, singleMsg()); err != nil {
		t.Fatalf("local SMTP should succeed when explicitly opted in: %v", err)
	}
	if !f.sawCommand("EHLO") {
		t.Fatal("did not see EHLO--session was not actually established")
	}
}
