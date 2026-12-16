package notify

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Filter is the contract for the notification_channels.filter JSONB column: per-channel filtering rules.
// All fields are optional; defaults mean "no filtering" -- which is also the fallback semantics for malformed configs, see ParseFilter.
type Filter struct {
	// MinSeverity is the minimum severity threshold (low/medium/high/critical); empty = no threshold.
	MinSeverity string `json:"min_severity"`
	// Empty TaskIDs / AssetIDs slices mean unrestricted; non-empty slices require an intersection with the event.
	TaskIDs  []int64 `json:"task_ids"`
	AssetIDs []int64 `json:"asset_ids"`
	// Empty VulnClassInclude accepts all; non-empty requires vulnclass to match at least one keyword.
	// VulnClassExclude excludes the event if any keyword matches (exclusion takes precedence over inclusion).
	// Matching uses case-insensitive substrings -- safer than regex: a bad regex from a user won't silently break the channel.
	VulnClassInclude []string `json:"vulnclass_include"`
	VulnClassExclude []string `json:"vulnclass_exclude"`
	// OnStatusChange determines whether this channel receives vulnerability status change events (only meaningful in realtime mode).
	OnStatusChange bool `json:"on_status_change"`
}

// ParseFilter parses the channel filter configuration.
//
// **Never returns an error.** This is an intentional design choice: malformed filter configs
// always degrade to the zero-value Filter (= no filtering = match all), because for a vulnerability
// notification system, **sending an extra alert is far better than silently dropping a high-severity one**.
// Turning a parse failure into "do not send" would give the user a channel that looks configured
// but never sends anything -- the worst failure mode.
func ParseFilter(raw []byte) Filter {
	var f Filter
	if len(raw) == 0 {
		return f
	}
	// On parse failure, f remains the zero value (no filtering).
	_ = json.Unmarshal(raw, &f)
	return f
}

// ValidMinSeverity reports whether s is a valid severity threshold (an empty string means no threshold).
func ValidMinSeverity(s string) bool {
	if s == "" {
		return true
	}
	_, ok := severityRank[s]
	return ok
}

// Validate validates fields in the filter config that have **restricted values**, called when saving a channel.
//
// Why this must be blocked on write: Match evaluates unknown thresholds as `rank >= 0`, which is always true --
// meaning a single typo in min_severity ("hgih") would **silently disable** the filter and turn it into
// "send all". While that aligns with this package's "prefer over-notifying to missing alerts" principle (no alerts are lost),
// the consequence is that users think they configured tiered alerts while flooding the group with everything,
// with no indication of the misconfiguration. Such "silent degradation" should be caught at the entry point.
//
// Note that Validate is only used on the **write** path. The read path still uses ParseFilter's lenient semantics,
// so existing bad values in historical data will not prevent the entire channel from loading.
func (f Filter) Validate() error {
	if !ValidMinSeverity(f.MinSeverity) {
		return fmt.Errorf("invalid minimum severity %q; allowed values: low / medium / high / critical, or leave empty for unrestricted", f.MinSeverity)
	}
	return nil
}

// Match determines whether an event should be delivered to a channel with this filter.
//
// **Never returns an error**, for the same reason as ParseFilter: any internal anomaly is treated as a "match".
// Evaluation order: event type -> severity threshold -> task/asset scope -> vulnerability class keywords.
func Match(f Filter, s Snapshot) bool {
	// Status change events are only received by channels that explicitly opt in. Off by default, because most users
	// expect "notifications" to mean "new vulnerability found" rather than a play-by-play of every status transition.
	if s.Kind == EventFindingStatusChanged && !f.OnStatusChange {
		return false
	}
	if !AtLeast(s.Severity, f.MinSeverity) {
		return false
	}
	if len(f.TaskIDs) > 0 && !slices.Contains(f.TaskIDs, s.TaskID) {
		return false
	}
	if len(f.AssetIDs) > 0 && !intersectsInt(f.AssetIDs, s.AssetIDs) {
		return false
	}
	// Exclusion takes precedence: matching any exclude keyword drops it immediately, even if it also matched the include list.
	if len(f.VulnClassExclude) > 0 && containsAnyFold(s.VulnClass, f.VulnClassExclude) {
		return false
	}
	if len(f.VulnClassInclude) > 0 && !containsAnyFold(s.VulnClass, f.VulnClassInclude) {
		return false
	}
	return true
}

func intersectsInt(a, b []int64) bool {
	// Linear scan is plenty for small sets; both sides are on the order of dozens of manually selected items,
	// so building a map costs more than it saves.
	for _, v := range b {
		if slices.Contains(a, v) {
			return true
		}
	}
	return false
}

// containsAnyFold reports whether s contains any keyword from keywords (case-insensitive).
func containsAnyFold(s string, keywords []string) bool {
	lower := strings.ToLower(s)
	for _, kw := range keywords {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw != "" && strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
