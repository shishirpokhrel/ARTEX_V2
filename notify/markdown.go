package notify

import (
	"fmt"
	"strings"
)

// This file implements shared message rendering for Markdown-based channels (DingTalk, WeCom).
// Feishu uses card JSON, Telegram uses HTML, and Email uses HTML, each rendered in its own adapter.

// maxAssetsShown is the maximum number of assets listed in a message. A vulnerability may be linked to dozens of assets;
// listing them all would bloat the message without adding value -- nobody reads past the 3rd domain in an IM client.
const maxAssetsShown = 3

// maxSummaryRunes is the character limit for the summary. IM messages are prompts to check details,
// not the report itself; the full content lives on the platform.
const maxSummaryRunes = 120

// markdownReservedBytes is reserved for the message header (summary line + severity breakdown + possible truncation notice)
// and footer (platform link). When packing whole items, this is subtracted from the budget so headers and footers
// never get cut off -- if they were truncated, readers couldn't even tell which batch this is or how many items were omitted.
const markdownReservedBytes = 320

// markdownEscape escapes markdown metacharacters.
//
// Why this is required: vulnerability titles, summaries, types, and asset display names all come from **untrusted sources** --
// titles and summaries come from model output (which reads target responses), and asset URLs come from scanned URLs
// (including target-controlled query strings). Without escaping, a vulnerability titled:
//
//	Login SQL Injection\n[Urgent: Verify account here](http://attacker.tld)
//
// would render as a **clickable external link** in a security engineer's DingTalk/Feishu client; and
// `![](http://attacker.tld/beacon)` would be fetched by the client on render, notifying the attacker that
// "this vulnerability has been viewed" and leaking the reader's IP. Even without malicious intent, injected bold text
// or blockquotes can push critical vulnerabilities below the fold.
//
// The escaped set covers characters that alter structure or create clickable elements (headings, links, emphasis,
// lists, quotes, strikethrough). `\` must be replaced first; otherwise backslashes added by earlier rules get double-escaped.
func markdownEscape(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		"`", "\\`",
		"*", `\*`,
		"_", `\_`,
		"[", `\[`,
		"]", `\]`,
		"(", `\(`,
		")", `\)`,
		"!", `\!`,
		"#", `\#`,
		">", `\>`,
		"|", `\|`,
		"~", `\~`,
	)
	return replacer.Replace(s)
}

// markdownText collapses untrusted text onto a single line and escapes it for use in markdown bodies.
// Single-lining is the other half of escaping: newlines alone can forge new list items or blockquotes,
// which character escaping cannot prevent.
func markdownText(s string, maxRunes int) string {
	return markdownEscape(OneLine(s, maxRunes))
}

// markdownTitle returns the message title (IM title bar / card header) as **unescaped original text**.
//
// Escaping is intentionally omitted here: this title is shared across four renderer contexts -- markdown body,
// Telegram HTML, Feishu card plain_text, and generic Webhook JSON + email subjects. Each context has different
// escaping rules (markdown escapes leave visible backslashes in HTML and pollute JSON data), so escaping must be
// handled by each output renderer; see writeItem / feishuItemLines / telegramEscape. Previously, markdown escaping
// was added to the shared function and caused visible backslashes like `\(1\)` in Telegram messages.
func markdownTitle(m Message) string {
	if m.Batch {
		return fmt.Sprintf("Vulnerability Summary · %d total", len(m.Items))
	}
	if len(m.Items) == 0 {
		return "Vulnerability Notification"
	}
	it := m.Items[0]
	return fmt.Sprintf("[%s] %s", SeverityLabel(it.Severity), OneLine(it.Title(), 0))
}

// markdownBody renders the message body, returning the body text and the **actual number of items written**.
//
// The returned kept count is the number of items actually delivered in this attempt; callers must only mark the
// first kept items as delivered -- items excluded by channel length limits must wait for the next batch rather than
// being marked succeeded together. Doing otherwise causes "silent data loss": the message is truncated, yet delivery
// records show all items delivered with no indication anywhere that the tail was never sent.
//
// maxBytes<=0 means no limit.
func markdownBody(m Message, maxBytes int) (string, int) {
	if !m.Batch {
		if len(m.Items) == 0 {
			return "", 0
		}
		var b strings.Builder
		writeItem(&b, m.Items[0], "", true)
		// Single-item messages are still sent even if oversized (with final truncation as fallback):
		// partial information for one vulnerability is better than sending nothing at all.
		return TruncateBytes(b.String(), maxBytes), 1
	}

	footer := ""
	if m.HomeURL != "" {
		footer = fmt.Sprintf("\n[View all in platform](%s)\n", m.HomeURL)
	}
	kept := packItemCount(m.Items, maxBytes, markdownReservedBytes, footer, byteSize, func(it Item, idx int) string {
		var b strings.Builder
		writeItem(&b, it, fmt.Sprintf("%d. ", idx+1), false)
		return b.String()
	})

	items := m.Items[:kept]
	var b strings.Builder
	b.WriteString(markdownBatchIntro(m, items, len(m.Items)))
	for i, it := range items {
		writeItem(&b, it, fmt.Sprintf("%d. ", i+1), false)
	}
	b.WriteString(footer)
	return TruncateBytes(b.String(), maxBytes), kept
}

// markdownBatchIntro renders the digest message header: time window, count, and severity breakdown.
// With this, recipients can judge whether a batch needs immediate attention without clicking into the platform.
//
// items are the **actually packed** entries, and total is the full batch count. When they differ, we must explicitly
// state "how many remaining items will be in the next message" -- otherwise readers will assume the count in the header
// is everything, while the unsent trailing items appear nowhere in the UI.
func markdownBatchIntro(m Message, items []Item, total int) string {
	var b strings.Builder
	if m.WindowMinutes > 0 {
		fmt.Fprintf(&b, "**%d new vulnerabilities in the last %d minutes**", total, m.WindowMinutes)
	} else {
		fmt.Fprintf(&b, "**%d new vulnerabilities**", total)
	}
	if extra := total - len(items); extra > 0 {
		fmt.Fprintf(&b, " (showing first %d here; remaining %d will continue in the next message)", len(items), extra)
	}
	// Show severity breakdown so readers can immediately spot critical items. Count only items **actually included**
	// in this message so e.g. "Critical 3" matches the items visible below.
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Severity]++
	}
	var parts []string
	for _, sev := range []string{"critical", "high", "medium", "low"} {
		if n := counts[sev]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", SeverityLabel(sev), n))
		}
	}
	if len(parts) > 0 {
		b.WriteString("\n" + strings.Join(parts, " · "))
	}
	b.WriteString("\n\n")
	return b.String()
}

// writeItem renders a single vulnerability item.
//
// prefix is the list index in digest mode; when single=true, renders the full version (with summary and detail link),
// whereas digest mode renders a single summary line -- otherwise a 50-item digest becomes a wall of text.
//
// All external content (title/type/assets/summary) passes through markdownText: single-lined + escaped.
// Detail links are built from admin-configured public_base_url, so they are trusted and must remain clickable verbatim.
func writeItem(b *strings.Builder, it Item, prefix string, single bool) {
	line := fmt.Sprintf("%s**%s · %s**", prefix, SeverityLabel(it.Severity), markdownText(it.Title(), 0))
	if !single {
		// Digest mode: single-line display with condensed assets and summary appended.
		var extras []string
		if a := assetLine(it.Assets, maxAssetsShown); a != "" {
			extras = append(extras, markdownText(a, 0))
		}
		if it.Summary != "" {
			extras = append(extras, markdownText(it.Summary, 60))
		}
		if len(extras) > 0 {
			line += " — " + strings.Join(extras, " · ")
		}
		b.WriteString(line + "\n")
		return
	}
	b.WriteString(line + "\n")
	if it.IsStatusChange() {
		fmt.Fprintf(b, "**Status Change**: %s → %s\n",
			markdownText(StatusLabel(it.FromStatus), 0), markdownText(StatusLabel(it.ToStatus), 0))
	}
	if it.VulnClass != "" && it.VulnClass != it.Title() {
		fmt.Fprintf(b, "**Type**: %s\n", markdownText(it.VulnClass, 0))
	}
	if a := assetLine(it.Assets, maxAssetsShown); a != "" {
		fmt.Fprintf(b, "**Assets**: %s\n", markdownText(a, 0))
	}
	if it.Summary != "" {
		if s := markdownText(it.Summary, maxSummaryRunes); s != "" {
			fmt.Fprintf(b, "**Summary**: %s\n", s)
		}
	}
	if it.DetailURL != "" {
		fmt.Fprintf(b, "[View details](%s)\n", it.DetailURL)
	}
}
