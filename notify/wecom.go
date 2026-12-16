package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// weComMarkdownLimit is the hard byte (not rune) limit for WeCom group bot markdown content.
// This is the tightest limit among all six channels and the main reason TruncateBytes exists.
const weComMarkdownLimit = 4096

// weComChannel implements WeCom (Enterprise WeChat) group bots.
//
// Platform characteristics:
//   - Authenticated solely via the key in the URL, with no signing support--so the webhook URL
//     itself is the entire credential.
//   - markdown content is capped at 4096 **bytes**; exceeding it rejects the entire message
//     (not truncated). At 3 bytes per Chinese character, only ~1300 characters fit, requiring
//     client-side truncation.
//   - Rate limited at 20 messages/minute, also guarded by client-side rate limiting.
type weComChannel struct{}

func (weComChannel) Kind() string { return KindWeCom }

func (weComChannel) DefaultRatePerMin() int { return 20 }

// WeCom has only one credential field (the key in the Webhook URL) and does not support signing--
// the full URL is the entire credential, with no other fields needing masking.
func (weComChannel) SecretKeys() []string { return []string{"webhook"} }

// WeCom has only the webhook field, which is both destination and credential, so there are no
// leftover credentials when changing the destination.
func (weComChannel) DestinationKeys() []string { return []string{"webhook"} }

func (weComChannel) Validate(cfg map[string]any) error {
	hook := cfgString(cfg, "webhook")
	if hook == "" {
		return errors.New("missing Webhook URL")
	}
	if err := validateHTTPURL(hook); err != nil {
		return fmt.Errorf("invalid Webhook URL: %w", err)
	}
	return nil
}

func (c weComChannel) Send(ctx context.Context, cfg map[string]any, m Message) (int, error) {
	if err := c.Validate(cfg); err != nil {
		return 0, Permanent(err)
	}
	// Batch summaries can be long (50 items x 1 line each + prefix), easily exceeding 4096 bytes.
	// Truncate here instead of hitting platform rejection: rejection drops the whole batch,
	// whereas truncation at least delivers the leading items.
	content, kept := markdownBody(m, weComMarkdownLimit)
	payload := map[string]any{
		"msgtype":  "markdown",
		"markdown": map[string]any{"content": content},
	}
	raw, err := doJSON(ctx, "POST", cfgString(cfg, "webhook"), nil, payload)
	if err != nil {
		return 0, err
	}
	var res struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return 0, fmt.Errorf("failed to parse WeCom response: %w (%s)", err, snippet(raw))
	}
	if res.ErrCode != 0 {
		// 45009 means API rate limit exceeded--the platform's window rolls over, so backoff + retry
		// works and is explicitly marked retryable. Reaching here means client rate_per_min is too
		// aggressive; retries are a fallback, and the real fix is lowering the channel's rate limit.
		if res.ErrCode == 45009 {
			return 0, fmt.Errorf("WeCom rate limited %d: %s", res.ErrCode, res.ErrMsg)
		}
		// 93000 means invalid webhook key--permanent failure that will not self-heal on retry.
		return 0, Permanent(fmt.Errorf("WeCom returned error %d: %s", res.ErrCode, res.ErrMsg))
	}
	return kept, nil
}
