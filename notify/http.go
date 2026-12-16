package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"
)

// allowLocalTargets determines whether message delivery to loopback / link-local addresses is permitted.
//
// Denied by default. These address ranges are not where IM bots or public mail servers live, and the targets
// they can reach are sensitive: admin ports of co-located services on the same host, as well as cloud metadata
// endpoints (169.254.169.254, which expose instance credentials). Delivery targets are configured by admins,
// but an admin session hijacked via XSS/CSRF, or a second user sharing the same JWT, could modify the config
// to exfiltrate response contents -- doJSON writes the first 200 bytes of 4xx/5xx responses into last_error,
// which the delivery history API echoes back, forming a semi-blind read primitive.
//
// However, a "local SMTP relay" (postfix on 127.0.0.1:25) is a common self-hosted mail setup,
// and blocking it unconditionally would break legitimate users. So we provide an explicit escape hatch
// rather than hardcoding an allowlist: set ARTEX_NOTIFY_ALLOW_LOCAL=1 to permit it.
//
// Exported as AllowLocalTargetsEnv so tests can enable it explicitly -- tests in this package and the server
// package heavily use httptest mock receivers on 127.0.0.1, which would all be blocked by the guard otherwise.
const AllowLocalTargetsEnv = "ARTEX_NOTIFY_ALLOW_LOCAL"

func allowLocalTargets() bool {
	v := strings.TrimSpace(os.Getenv(AllowLocalTargetsEnv))
	return v == "1" || strings.EqualFold(v, "true")
}

// isBlockedDialIP reports whether the target IP belongs to an address range disallowed by default.
//
// Only rejects loopback, link-local (including cloud metadata 169.254.169.254), unspecified, and multicast.
// **Does NOT reject** RFC1918 private networks: self-hosted Mattermost / SMTP relays on internal networks
// are common legitimate deployments, and blocking them would render the feature unusable in real environments.
// This tradeoff is deliberate -- protection must block truly sensitive targets without breaking normal deployments.
func isBlockedDialIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	// IPv4-mapped IPv6 (::ffff:127.0.0.1) must be converted back to IPv4 before checking, or it bypasses the guard.
	if v4 := ip.To4(); v4 != nil {
		ip = v4
	}
	return ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}

// blockInternalDial is the Dialer.Control hook for http.Transport, checking the target address
// **at connection establishment time**.
//
// Why enforce this at dial time rather than only when saving config: this is the actual enforcement point.
// It covers both bypasses of save-time validation -- DNS rebinding (resolving to a public IP during validation
// and an internal IP when actually connecting) and redirects (though cross-host redirects are already rejected,
// same-host redirects could still alter paths).
func blockInternalDial(_, address string, _ syscall.RawConn) error {
	if allowLocalTargets() {
		return nil
	}
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("failed to parse target address %q", host)
	}
	if isBlockedDialIP(ip) {
		return fmt.Errorf("refusing delivery to loopback/link-local address %s (if you must deliver to a local service, set %s=1)", ip, AllowLocalTargetsEnv)
	}
	return nil
}

// notifyTransport wraps the default Transport with only a dial guard.
// Uses Clone to preserve all default tuning (connection pool, HTTP/2, timeouts, proxy, etc.),
// avoiding unintended changes to other behavior when adding a single check.
var notifyTransport = func() *http.Transport {
	t, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return &http.Transport{}
	}
	clone := t.Clone()
	clone.DialContext = (&net.Dialer{Timeout: 10 * time.Second, Control: blockInternalDial}).DialContext
	return clone
}()

// httpClient is shared by all channel deliveries.
//
// Intentionally **does not** reuse the project's global egress proxy (server-side GlobalProxy): that proxy
// is for pentest target traffic and is often an unstable tunnel, whereas notification reliability should not
// be held hostage by target network jitter. IM pushes connect directly. Timeout is 15 seconds -- any peer
// slower than that is effectively in a failure state.
//
// Rejects cross-host redirects: delivery targets are always a "fixed endpoint" and normally never redirect
// to another host; meanwhile, credentials for these providers (DingTalk access_token, WeCom key, Telegram
// bot token) live **right in the URL**, so following a cross-host redirect hands credentials over to the
// redirect target. Same-host redirects (such as appending a trailing slash) are still permitted.
var httpClient = &http.Client{
	Timeout:   15 * time.Second,
	Transport: notifyTransport,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		if len(via) > 0 && req.URL.Host != via[0].URL.Host {
			return fmt.Errorf("refusing cross-host redirect (%s → %s)", via[0].URL.Host, req.URL.Host)
		}
		return nil
	},
}

// respBodyLimit caps how much of the response body is read. An aberrant peer might return huge payloads,
// whereas we only need the error code and a short error snippet for display in delivery history.
const respBodyLimit = 8 << 10

// doJSON sends a single request and returns the bounded response body.
//
// Sends an empty body when payload is nil (for GET or endpoints that do not expect a body).
// Entries in headers are attached verbatim for custom headers on generic webhooks.
//
// Error classification is this function's core responsibility: network-layer failures and 5xx/408/429 are
// classified as "retryable", while other 4xx statuses are "permanent failures" -- retrying a 403 just spams
// the same error into logs three times.
func doJSON(ctx context.Context, method, url string, headers map[string]string, payload any) ([]byte, error) {
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			// Serialization failure is a local bug (wrong config field type); retrying will not help.
			return nil, Permanent(fmt.Errorf("failed to marshal request body: %w", err))
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		// Invalid URL -- most likely a user typo in the address, which is a permanent failure.
		// Must not pass err through verbatim here either: url.Parse errors contain the full URL.
		return nil, Permanent(fmt.Errorf("invalid request URL: %s", redactRequestTarget(url)))
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		// Connection refused, DNS failure, timeout -- usually transient, hand off to backoff retry.
		//
		// Error text must be redacted before propagation. Reason: http.Client.Do returns *url.Error,
		// whose Error() is `Op "full URL": underlying error`, and for these providers the credentials
		// **live inside the URL** (DingTalk access_token, WeCom key, Feishu hook id, Telegram /bot<token>/).
		// Without redaction, credentials flow out to four places: notification_deliveries.last_error
		// (stored in plaintext), the delivery history API response (**bypassing channel config masking**),
		// server logs, and the 502 error text returned to the frontend by the test-send endpoint.
		return nil, fmt.Errorf("request failed: %s", redactTransportError(err))
	}
	defer resp.Body.Close()
	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, respBodyLimit))
	if readErr != nil {
		return nil, fmt.Errorf("failed to read response: %w", readErr)
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return raw, nil
	}
	// 429 (rate limit) and 408 (timeout) are worth retrying; other 4xx indicate config or auth issues.
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusRequestTimeout {
		return nil, fmt.Errorf("upstream rate-limited or timed out (HTTP %d): %s", resp.StatusCode, snippet(raw))
	}
	if resp.StatusCode >= 500 {
		return nil, fmt.Errorf("upstream server error (HTTP %d): %s", resp.StatusCode, snippet(raw))
	}
	return nil, Permanent(fmt.Errorf("upstream rejected request (HTTP %d): %s", resp.StatusCode, snippet(raw)))
}

// snippet collapses the response body into a short single-line string for error messages. Responses may contain
// newlines and excessive whitespace, which would break the layout of the delivery history page if stored raw in last_error.
func snippet(raw []byte) string {
	return OneLine(string(raw), 200)
}

// redactRequestTarget collapses a delivery URL into "scheme://host/…" for error messages.
//
// This is the single address redaction standard in this package, intentionally **brutal**: everything except
// scheme and host is discarded. There is no "generic yet safe" way to guess which URL segment holds credentials:
//
//	DingTalk  credential in query       /robot/send?access_token=xxx
//	WeCom     credential in query       /cgi-bin/webhook/send?key=xxx
//	Feishu    credential in **path tail** /open-apis/bot/v2/hook/<hook_id>
//	Telegram  credential in **path mid**  /bot<token>/sendMessage
//
// Trying to "preserve only the useful parts" requires per-channel patches, and missing even one provider
// causes a credential leak. Keeping host is enough for troubleshooting (DNS, connectivity, cert issues),
// while the specific bot is identified via the masked suffix hint in channel config.
//
// Returns a fixed placeholder on parse failure -- never echoes the raw string back.
func redactRequestTarget(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "(unparseable address)"
	}
	return u.Scheme + "://" + u.Host + "/…"
}

// redactTransportError strips the URL from transport errors, keeping only the underlying cause.
//
// *url.Error has fields {Op, URL, Err}, and Error() prints the full URL.
// Here we read the Err field explicitly to bypass Error() -- much more reliable than post-hoc string replacement,
// which would have to handle URL-encoded/escaped variants and easily miss edge cases.
func redactTransportError(err error) string {
	var uerr *url.Error
	if errors.As(err, &uerr) {
		host := ""
		if u, parseErr := url.Parse(uerr.URL); parseErr == nil {
			host = u.Host
		}
		if uerr.Err != nil {
			return fmt.Sprintf("%s %s: %s", uerr.Op, host, uerr.Err)
		}
		return fmt.Sprintf("%s %s: unknown error", uerr.Op, host)
	}
	// Non-*url.Error values (such as redirect policy errors) may also contain URLs; redact them uniformly.
	return redactURLsInText(err.Error())
}

// redactURLsInText replaces any http(s) URLs appearing in text with their redacted form.
//
// Fallback for errors whose structured fields are unavailable (redirect policy errors, third-party custom errors).
// Matches http/https prefixes and splits on whitespace or quotes -- URLs cannot contain either.
func redactURLsInText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		rest := s[i:]
		if strings.HasPrefix(rest, "http://") || strings.HasPrefix(rest, "https://") {
			end := len(rest)
			if j := strings.IndexAny(rest, " \t\n\"'"); j >= 0 {
				end = j
			}
			b.WriteString(redactRequestTarget(rest[:end]))
			i += end
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
