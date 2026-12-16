package notify

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"
)

// dingTalkChannel implements the DingTalk custom robot adapter.
//
// Platform behavior driving these design choices:
//   - Rate limit is 20 messages/minute per bot; excess messages may be silently dropped
//     (still returning HTTP 200), so throttling must happen client-side (see DefaultRatePerMin).
//   - Security options (pick at least one): signature / custom keywords / IP allowlist.
//     Signing is the only option independent of message content, so we support signing
//     (as well as bare webhooks with none enabled).
//   - Both success and failure return HTTP 200 and use errcode in the JSON body;
//     ignoring errcode would misreport failed deliveries as succeeded.
type dingTalkChannel struct{}

func (dingTalkChannel) Kind() string { return KindDingTalk }

func (dingTalkChannel) DefaultRatePerMin() int { return 20 }

// DingTalk's webhook URL embeds access_token and is itself a credential, so mask both.
func (dingTalkChannel) SecretKeys() []string { return []string{"webhook", "secret"} }

// The destination is the DingTalk webhook URL; changing it requires re-specifying the signing secret.
func (dingTalkChannel) DestinationKeys() []string { return []string{"webhook"} }

func (dingTalkChannel) Validate(cfg map[string]any) error {
	hook := cfgString(cfg, "webhook")
	if hook == "" {
		return errors.New("Webhook URL is required")
	}
	if err := validateHTTPURL(hook); err != nil {
		return fmt.Errorf("invalid Webhook URL: %w", err)
	}
	return nil
}

// Send delivers a message. Uses ActionCard (with a button) for single items with a detail URL;
// otherwise sends a markdown message.
func (c dingTalkChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error) {
	hook := cfgString(cfg, "webhook")
	if err := c.Validate(cfg); err != nil {
		return 0, Permanent(err)
	}
	endpoint, err := dingTalkSignedURL(hook, cfgString(cfg, "secret"), time.Now())
	if err != nil {
		return 0, Permanent(err)
	}

	title := markdownTitle(m)
	// DingTalk markdown has no documented hard byte limit, so enforce a cap to guard against bloated evidence fields.
	text, kept := markdownBody(m, 20000)

	var payload any
	if !m.Batch && len(m.Items) == 1 && m.Items[0].DetailURL != "" {
		payload = map[string]any{
			"msgtype": "actionCard",
			"actionCard": map[string]any{
				"title":          title,
				"text":           text,
				"btnOrientation": "0",
				"singleTitle":    "View Details",
				"singleURL":      m.Items[0].DetailURL,
			},
		}
	} else {
		payload = map[string]any{
			"msgtype":  "markdown",
			"markdown": map[string]any{"title": title, "text": text},
		}
	}

	raw, err := doJSON(ctx, "POST", endpoint, nil, payload)
	if err != nil {
		return 0, err
	}
	// DingTalk embeds business errors inside HTTP 200 responses.
	var res struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return 0, fmt.Errorf("failed to parse DingTalk response: %w (%s)", err, snippet(raw))
	}
	if res.ErrCode != 0 {
		// 301000 is signature verification failure, 310000 is keyword mismatch--both are
		// configuration errors that retrying will never fix.
		return 0, Permanent(fmt.Errorf("DingTalk returned error %d: %s", res.ErrCode, res.ErrMsg))
	}
	return kept, nil
}

// dingTalkSignedURL appends timestamp and sign query parameters per DingTalk's signing spec.
//
// Spec: stringToSign = timestamp + "\n" + secret; HMAC-SHA256 key is also secret;
// base64-encode and URL-encode the result. timestamp is in milliseconds.
// When secret is empty, returns hook unchanged to support unsigned bots.
func dingTalkSignedURL(hook, secret string, now time.Time) (string, error) {
	if secret == "" {
		return hook, nil
	}
	ts := strconv.FormatInt(now.UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "\n" + secret))
	sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	u, err := url.Parse(hook)
	if err != nil {
		// Do not pass err through: url.Parse error text includes the full URL (with access_token).
		return "", fmt.Errorf("failed to parse Webhook URL: %s", redactRequestTarget(hook))
	}
	q := u.Query()
	q.Set("timestamp", ts)
	q.Set("sign", sign)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// validateHTTPURL verifies that the URL is parseable, uses a supported scheme,
// and checks literal IP destinations against internal-network blocks.
//
// Two important details:
//
//  1. Error messages must be redacted. url.Parse returns *url.Error whose Error()
//     includes the full raw URL, which for these channels embeds credentials
//     (DingTalk access_token, WeCom key, Telegram bot token, Feishu hook id).
//     Returning err directly would leak secrets into test-endpoint 400 responses,
//     persisted delivery last_error records, server logs, and delivery history APIs.
//
//  2. Literal IPs are checked immediately, while hostnames are checked at dial time
//     (blockInternalDial is the final enforcement point and covers DNS rebinding).
//     Checking literal IPs here gives immediate feedback on save rather than failing
//     only on the first delivery.
//
// Restricting schemes is defensive: schemes like file:// or gopher:// can cause
// unexpected http.Client behavior (already blocked by scheme checks, with no reason to allow).
func validateHTTPURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("unable to parse URL (%s)", redactRequestTarget(raw))
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("only http/https are supported, got %q", u.Scheme)
	}
	if u.Host == "" {
		return errors.New("hostname is required")
	}
	if ip := net.ParseIP(u.Hostname()); ip != nil && isBlockedDialIP(ip) && !allowLocalTargets() {
		return fmt.Errorf("refusing to deliver to loopback/link-local address %s (set %s=1 if local delivery is intentional)", ip, AllowLocalTargetsEnv)
	}
	return nil
}
