// Package notify implements the IM / email notification channel adapter layer
// for vulnerability findings.
//
// Layering: this package is a **leaf package** depending only on the standard
// library. It knows nothing about the database or server. Channel configuration
// is passed as map[string]any (corresponding to the notification_channels.config
// JSONB column), and content to send is passed as Message. Splitting it this way
// lets error-prone logic like signature calculation, UTF-8 truncation, and
// filter matching be unit-tested without PostgreSQL, leaving orchestration to
// the server side.
//
// Concurrency contract: Channel implementations must be **stateless**. A single
// Channel instance is reused concurrently across multiple channel configs (and
// even multiple bot instances of the same channel); all credentials must come
// from the cfg parameter, and fields like webhook URLs must never be cached on
// the implementation itself.
package notify

// Channel kind identifiers. Values also form the valid set for
// notification_channels.kind, validated via allowlist on the server side (like
// findings.status, avoiding a DB CHECK constraint so new channels are easy to add).
const (
	KindDingTalk = "dingtalk" // DingTalk custom bot
	KindFeishu   = "feishu"   // Feishu (including Lark) custom bot
	KindWeCom    = "wecom"    // WeCom group bot
	KindWebhook  = "webhook"  // Generic Webhook: custom method/headers/JSON template
	KindTelegram = "telegram" // Telegram Bot API
	KindEmail    = "email"    // SMTP email
)

// Event types corresponding to notification_events.kind.
const (
	EventFindingCreated       = "finding_created"
	EventFindingStatusChanged = "finding_status_changed"
)

// InitKind is the fallback kind when kind in config is empty.
const InitKind = KindDingTalk

// severityRank maps vulnerability severity to a comparable ordinal. Unknown
// severities return 0, so any min_severity setting filters out unknown
// severities -- when in doubt, don't notify to avoid false-positive noise.
var severityRank = map[string]int{
	"low":      1,
	"medium":   2,
	"high":     3,
	"critical": 4,
}

// SeverityRank returns the ordinal for a severity; unknown severities return 0.
func SeverityRank(severity string) int { return severityRank[severity] }

// SeverityLabel returns the severity label with an emoji prefix for message
// titles and card colors. Unknown severities are echoed as-is without inventing labels.
func SeverityLabel(severity string) string {
	switch severity {
	case "critical":
		return "🔴 Critical"
	case "high":
		return "🟠 High"
	case "medium":
		return "🟡 Medium"
	case "low":
		return "🔵 Low"
	default:
		return severity
	}
}

// StatusLabel translates remediation status into a human-readable label for
// status-change notifications.
func StatusLabel(status string) string {
	switch status {
	case "pending":
		return "Pending"
	case "in_progress":
		return "In Progress"
	case "confirmed":
		return "Confirmed"
	case "resolved":
		return "Resolved"
	case "fixed":
		return "Fixed"
	case "false_positive":
		return "False Positive"
	case "ignored":
		return "Ignored"
	case "duplicate":
		return "Duplicate"
	case "risk_accepted":
		return "Risk Accepted"
	default:
		return status
	}
}

// AtLeast checks whether severity meets the min threshold. An empty min means no
// threshold, allowing everything. Note that unknown severity has ordinal 0 and
// is rejected by any non-empty min (see severityRank comment).
func AtLeast(severity, min string) bool {
	if min == "" {
		return true
	}
	return SeverityRank(severity) >= SeverityRank(min)
}
