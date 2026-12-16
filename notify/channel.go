package notify

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// Channel is a notification channel adapter. Implementations must be stateless:
// a single instance is reused concurrently across multiple channel configs,
// and all credentials are passed via the cfg parameter.
type Channel interface {
	// Kind returns the channel type identifier, which must match the registry key.
	Kind() string
	// Validate is called when saving a configuration to verify required fields and formats.
	// Returned errors are shown directly to the user configuring the channel, so messages
	// should name the missing/invalid field rather than saying a generic "invalid config".
	Validate(cfg map[string]any) error
	// Send delivers a message and returns the number of items actually delivered plus any error.
	//
	// Why return the item count: platforms enforce message size limits, so a digest
	// message may be truncated if the full batch does not fit. If the caller
	// unconditionally marked the whole batch as delivered, truncated items would
	// silently vanish--neither shown in the message nor flagged in delivery history,
	// leaving no way to know those findings were never sent. Returning kept allows
	// the caller to mark only the first kept items and leave the rest for the next batch.
	//
	// Returning a non-nil error indicates delivery failure; *PermanentError means
	// the failure should not be retried. On error, kept is meaningless and ignored.
	Send(ctx context.Context, cfg map[string]any, m Message) (int, error)
	// DefaultRatePerMin returns the platform's recommended per-minute rate limit,
	// used as the default throttle for newly created channel instances. 0 means no known limit.
	DefaultRatePerMin() int
	// SecretKeys returns the config keys that hold credentials. These values are
	// masked in API responses, and receiving a masked placeholder on update preserves
	// the existing value in the database. Only each implementation knows which fields
	// are secrets (e.g., WeCom's entire Webhook URL is a secret, whereas DingTalk's
	// secret is its signing secret alongside the webhook), so this must come from
	// the channel rather than being guessed by upper layers.
	SecretKeys() []string
	// DestinationKeys returns the config keys that determine where messages are sent.
	//
	// Like SecretKeys, this is security-sensitive: destination and credentials are
	// separate fields. If someone were allowed to change only the destination while
	// keeping masked credentials intact, anyone able to edit a channel could redirect
	// real stored credentials to a server they control, defeating config masking.
	// See PrepareConfigUpdate.
	DestinationKeys() []string
}

// registry holds all supported channels. We intentionally use an explicit map literal
// rather than init()-based self-registration so all available channels are visible in one
// place and adding a new channel surfaces missing entries at compile time instead of via
// runtime side effects.
var registry = map[string]Channel{
	KindDingTalk: dingTalkChannel{},
	KindFeishu:   feishuChannel{},
	KindWeCom:    weComChannel{},
	KindWebhook:  webhookChannel{},
	KindTelegram: telegramChannel{},
	KindEmail:    emailChannel{},
}

// Get returns the Channel implementation for kind.
func Get(kind string) (Channel, bool) {
	c, ok := registry[kind]
	return c, ok
}

// ValidKind reports whether kind is a supported channel type.
func ValidKind(kind string) bool {
	_, ok := registry[kind]
	return ok
}

// Kinds returns all supported channel types in lexicographical order
// for stable UI dropdown rendering.
func Kinds() []string {
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// PermanentError marks a delivery failure that must not be retried (e.g., invalid
// credentials, rejected recipient, malformed payload). Retrying only helps transient
// errors (network jitter, rate limiting, upstream 5xx); backing off and retrying
// permanent failures can never succeed and only buries the real error in retry logs.
type PermanentError struct{ Err error }

func (e *PermanentError) Error() string { return e.Err.Error() }
func (e *PermanentError) Unwrap() error { return e.Err }

// Permanent wraps err as a permanent failure. Returns nil if err is nil,
// allowing `return Permanent(someCheck())`.
func Permanent(err error) error {
	if err == nil {
		return nil
	}
	return &PermanentError{Err: err}
}

// IsPermanent reports whether err or any error in its chain is a *PermanentError.
func IsPermanent(err error) bool {
	var pe *PermanentError
	return errors.As(err, &pe)
}

// ---- Config reading helpers ----
//
// Channel configs come from a JSONB column in the database and unmarshal via
// encoding/json into map[string]any, where numbers are float64 and arrays are []any.
// These helpers normalize those conversions and tolerate minor type mismatches from
// UI inputs (such as entering a port as a string).

// cfgString reads a string config value and trims surrounding whitespace
// (common when copy-pasting from web forms).
func cfgString(cfg map[string]any, key string) string {
	v, ok := cfg[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

// cfgInt reads an integer config value, accepting both float64 (JSON default) and strings.
func cfgInt(cfg map[string]any, key string) int {
	switch v := cfg[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0
		}
		return n
	default:
		return 0
	}
}

// cfgBool reads a boolean config value, accepting strings such as "true" and "1".
func cfgBool(cfg map[string]any, key string) bool {
	switch v := cfg[key].(type) {
	case bool:
		return v
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		return s == "true" || s == "1" || s == "yes"
	default:
		return false
	}
}

// cfgStrings reads a string slice config value, trimming whitespace and dropping empty strings.
func cfgStrings(cfg map[string]any, key string) []string {
	raw, ok := cfg[key].([]any)
	if !ok {
		// Also accept a single string for convenience when a form submits one value.
		if s := cfgString(cfg, key); s != "" {
			return []string{s}
		}
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			continue
		}
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// cfgMap reads a string map config value (e.g., custom HTTP headers),
// trimming keys and dropping empty keys.
func cfgMap(cfg map[string]any, key string) map[string]string {
	raw, ok := cfg[key].(map[string]any)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		s, ok := v.(string)
		if !ok {
			continue
		}
		out[k] = s
	}
	return out
}
