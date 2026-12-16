package notify

import (
	"strings"
	"unicode/utf8"
)

const ellipsis = "…"

// TruncateBytes truncates s to at most max bytes, guaranteeing valid UTF-8 without splitting a rune.
//
// Why rune-boundary truncation is required: WeCom group bot markdown has a hard 4096-**byte**
// limit (not character count), and a Chinese character takes 3 bytes. Slicing directly by byte
// offset can split a multi-byte character in half and produce invalid UTF-8--the platform will
// either reject the entire message or display replacement tofu boxes. Here we step backward from
// the budget offset to the nearest rune start byte (utf8.RuneStart checks continuation bytes 0b10xxxxxx).
//
// max<=0 means unlimited. An ellipsis is appended after truncation unless max is too small to fit it.
func TruncateBytes(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	budget := max - len(ellipsis)
	suffix := ellipsis
	if budget < 0 {
		// max is shorter than the ellipsis itself: omit the ellipsis and truncate raw to avoid exceeding max.
		budget = max
		suffix = ""
	}
	cut := budget
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + suffix
}

// OneLine collapses multi-line text into a single line by normalizing all whitespace, then truncates by rune count.
// Used for IM message title lines--summaries often contain newlines that would break table/header layout.
// max<=0 means unlimited.
func OneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	return TruncateRunes(s, max)
}

// TruncateRunes truncates s to at most max runes (not bytes), appending an ellipsis when truncated.
// max<=0 means unlimited.
//
// Compared with TruncateBytes, this matches platform semantics: WeCom limits by bytes while
// Telegram limits by characters (runes). Using the wrong unit won't return an error, but would
// cut messages far shorter than intended (1 CJK char = 3 bytes, so 4096 bytes is only ~1365 chars).
// Both functions must be kept and chosen per channel.
func TruncateRunes(s string, max int) string {
	if max <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max <= 1 {
		return string(runes[:max])
	}
	return string(runes[:max-1]) + ellipsis
}

// TruncateHTML truncates an HTML fragment by rune count without leaving broken tags behind.
//
// Naive character truncation on HTML can leave partial tags like `<a href="htt`, causing
// platform parsers to either reject the whole message or swallow the remaining body as attribute text.
// Here we truncate by rune count first, then trim back before any trailing unclosed `<`.
//
// Tag balancing (such as closing </b>) is intentionally omitted: Telegram's HTML parser
// auto-closes unclosed tags, whereas manual balancing must handle quoted attributes, comments,
// and self-closing tags with disproportionate complexity.
func TruncateHTML(s string, max int) string {
	if max <= 0 || len([]rune(s)) <= max {
		return s
	}
	cut := TruncateRunes(s, max)
	// If the tail ends in an unclosed `<` fragment (no `>` after the last `<`), trim before `<`.
	if lt := strings.LastIndex(cut, "<"); lt >= 0 && !strings.Contains(cut[lt:], ">") {
		cut = cut[:lt]
	}
	// Similarly, trim before a severed trailing HTML entity (e.g. `&amp;` cut into `&amp`).
	// A broken entity fragment in a strict parser can cause the **entire message** to be rejected;
	// oversized summary messages are common, so losing the whole notification is not worth it.
	if amp := strings.LastIndex(cut, "&"); amp >= 0 && !strings.Contains(cut[amp:], ";") {
		cut = cut[:amp]
	}
	return cut
}

// packItemCount calculates how many **complete** items fit within the budget for batch summary packing.
//
// Why pack whole items rather than rendering everything and truncating: truncation silently drops
// trailing items while their delivery records would still be marked delivered--neither the message
// nor the delivery history would show them, silently losing findings. Packing whole items keeps
// overflow items in storage for the next batch, and the returned count is what actually got delivered.
//
// Parameters: maxSize<=0 means unlimited; reserve is space reserved for header/footer;
// size measures length (platforms differ: WeCom/DingTalk use bytes, Telegram uses runes--using the
// wrong unit won't error, it just shrinks multi-byte messages far below the limit);
// render produces the actual text for item idx--length varies by content and cannot be estimated.
//
// Always returns at least 1 (when items is non-empty). An extraordinarily long single item must still
// be sent and handled by the caller's final truncation fallback, otherwise one oversized finding
// would permanently block the entire batch.
func packItemCount(items []Item, maxSize, reserve int, footer string, size func(string) int, render func(Item, int) string) int {
	if maxSize <= 0 {
		return len(items)
	}
	budget := maxSize - reserve - size(footer)
	if budget < 0 {
		budget = 0
	}
	used := 0
	for i, it := range items {
		used += size(render(it, i))
		if used > budget && i > 0 {
			return i
		}
	}
	return len(items)
}

// byteSize and runeSize are the two measurement units for packItemCount, named explicitly so
// call sites don't show bare func(s string) int closures where the unit isn't obvious at a glance.
func byteSize(s string) int { return len(s) }
func runeSize(s string) int { return utf8.RuneCountInString(s) }

// assetLine formats an asset list into a single display line, truncating past limit with a total count.
// A single finding may reference dozens of assets, and listing all of them would overflow the message.
func assetLine(assets []string, limit int) string {
	if len(assets) == 0 {
		return ""
	}
	if limit <= 0 || len(assets) <= limit {
		return strings.Join(assets, ", ")
	}
	return strings.Join(assets[:limit], ", ") + " (" + itoa(len(assets)) + " total)"
}

// itoa is a short alias for strconv.Itoa used solely for display formatting without importing strconv everywhere.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
