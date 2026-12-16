package notify

// Snapshot defines the schema of the notification_events.snapshot JSONB column.
// The db layer writes it within the finding persistence transaction, and the server
// layer's delivery engine reads it for filtering and rendering. It lives in this package
// because it is a notification-domain payload: db only serializes it without
// interpreting field semantics.
//
// Why store finding fields redundantly instead of querying them at render time:
// findings may later be renamed, re-rated, or change status, whereas notifications
// should reflect the conclusion at the time of the event--re-querying could produce
// a misleading "changed to low afterward" alert. It also avoids joining
// findings/tasks/assets during fan-out and rendering.
type Snapshot struct {
	// Event kind: finding_created / finding_status_changed
	Kind      string  `json:"kind"`
	FindingID int64   `json:"finding_id"`
	TaskID    int64   `json:"task_id"`
	VulnClass string  `json:"vulnclass"`
	Name      string  `json:"name"`
	Severity  string  `json:"severity"`
	Summary   string  `json:"summary"`
	AssetIDs  []int64 `json:"asset_ids"`
	// Non-empty only when kind=finding_status_changed.
	FromStatus string `json:"from_status,omitempty"`
	ToStatus   string `json:"to_status,omitempty"`
}

// Item represents a finding to be rendered and sent by a notification channel.
type Item struct {
	FindingID int64
	Name      string
	VulnClass string
	Severity  string
	Summary   string
	// Assets contains resolved display names (e.g., domains or IPs), populated by
	// the server layer because this package has no database access.
	Assets []string
	// DetailURL links back to the finding detail page; omitted when public_base_url is unset.
	DetailURL string
	// Used only for status-change events; rendered as "Pending -> Fixed" when both are non-empty.
	FromStatus string
	ToStatus   string
}

// IsStatusChange reports whether this item represents a status-change event.
func (i Item) IsStatusChange() bool { return i.FromStatus != "" || i.ToStatus != "" }

// Title returns the display title for the item: prefers the human-assigned name,
// falls back to vulnclass, and uses a placeholder if both are empty--never an empty title.
func (i Item) Title() string {
	if i.Name != "" {
		return i.Name
	}
	if i.VulnClass != "" {
		return i.VulnClass
	}
	return "(Unnamed Finding)"
}

// Message is the complete payload for a single channel delivery.
type Message struct {
	// Length 1 for single-item pushes; a full batch for digest notifications.
	// An empty slice is invalid; callers must ensure at least one item.
	Items []Item
	// When Batch=true, render as a digest message with a summary title, time window, and count.
	Batch bool
	// WindowMinutes is the digest window in minutes, used in "Last N minutes" text when Batch=true.
	// Passed explicitly from config rather than computed via time.Since at render time so
	// rendering remains deterministic and easy to test.
	WindowMinutes int
	// HomeURL is the platform dashboard URL (global public_base_url); omitted if empty.
	HomeURL string
}
