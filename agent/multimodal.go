package agent

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Autumn-27/norma/llm"
)

const (
	// attachmentManifestMarker matches the header emitted by server.composeAgentMessage.
	attachmentManifestMarker = "[User-Uploaded Attachments]"
	// maxInlineImageBytes caps a single inlined image file at 10 MiB.
	maxInlineImageBytes = 10 << 20
	// maxTotalInlineImageBytes caps total raw image bytes inlined in one LLM request at 20 MiB.
	maxTotalInlineImageBytes = 20 << 20
)

var attachmentSizeSuffix = regexp.MustCompile(`\s+\(\d+(?:\.\d+)?\s*(?:B|KB|MB|GB)\)$`)

type inlineImage struct {
	MimeType string
	Base64   string
}

// isSupportedImageExt returns true for image extensions supported by major vision models.
func isSupportedImageExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif":
		return true
	}
	return false
}

// detectImageMime verifies the file's magic bytes match a vision-supported image type.
func detectImageMime(data []byte) (string, bool) {
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/webp", "image/gif":
		return mime, true
	}
	return "", false
}

// extractAttachmentImagePaths parses absolute image paths from a user message's
// "[User-Uploaded Attachments]" section. Only paths whose immediate parent dir
// is "uploads" and whose extension is a supported image format are returned.
func extractAttachmentImagePaths(text string) []string {
	idx := strings.Index(text, attachmentManifestMarker)
	if idx < 0 {
		return nil
	}
	section := text[idx:]
	lines := strings.Split(section, "\n")
	var out []string
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			// Blank line ends the attachment list.
			if len(out) > 0 {
				break
			}
			continue
		}
		if !strings.HasPrefix(line, "- ") {
			break
		}
		entry := strings.TrimSpace(strings.TrimPrefix(line, "- "))
		entry = strings.TrimSpace(attachmentSizeSuffix.ReplaceAllString(entry, ""))
		if !filepath.IsAbs(entry) {
			continue
		}
		clean := filepath.Clean(entry)
		if filepath.Base(filepath.Dir(clean)) != "uploads" {
			continue
		}
		if !isSupportedImageExt(clean) {
			continue
		}
		out = append(out, clean)
	}
	return out
}

// loadInlineImages reads and base64-encodes the image files at paths, respecting
// per-file and per-request byte budgets. Missing, unreadable, oversized, or
// non-image files are silently skipped so the text manifest still reaches the model.
func loadInlineImages(paths []string, remainingBudget *int64) []inlineImage {
	if len(paths) == 0 || *remainingBudget <= 0 {
		return nil
	}
	var imgs []inlineImage
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() <= 0 || fi.Size() > maxInlineImageBytes {
			continue
		}
		if fi.Size() > *remainingBudget {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		mime, ok := detectImageMime(data)
		if !ok {
			continue
		}
		*remainingBudget -= int64(len(data))
		imgs = append(imgs, inlineImage{
			MimeType: mime,
			Base64:   base64.StdEncoding.EncodeToString(data),
		})
	}
	return imgs
}

// injectMultimodalImages inspects an outgoing LLM HTTP request body and upgrades
// any user message referencing uploaded image attachments into multimodal content
// blocks (OpenAI Chat Completions, OpenAI Responses, or Anthropic Messages).
// If no image attachments are found, req is left completely untouched.
func injectMultimodalImages(req *http.Request, format llm.Format) {
	if req == nil || req.Body == nil || req.Method != http.MethodPost {
		return
	}
	raw := readRequestBody(req)
	if len(raw) == 0 || !bytes.Contains(raw, []byte(attachmentManifestMarker)) {
		return
	}
	var updated []byte
	var changed bool
	switch format {
	case llm.FormatOpenAI:
		updated, changed = injectOpenAIChatImages(raw)
	case llm.FormatOpenAIResponses:
		updated, changed = injectOpenAIResponsesImages(raw)
	case llm.FormatAnthropic:
		updated, changed = injectAnthropicImages(raw)
	default:
		return
	}
	if !changed || len(updated) == 0 {
		return
	}
	req.Body = io.NopCloser(bytes.NewReader(updated))
	req.ContentLength = int64(len(updated))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(updated)), nil
	}
}

func readRequestBody(req *http.Request) []byte {
	if req.GetBody != nil {
		rc, err := req.GetBody()
		if err == nil {
			defer rc.Close()
			if b, err := io.ReadAll(rc); err == nil {
				return b
			}
		}
	}
	b, err := io.ReadAll(req.Body)
	if err != nil {
		return nil
	}
	req.Body = io.NopCloser(bytes.NewReader(b))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(b)), nil
	}
	return b
}

// injectOpenAIChatImages converts OpenAI Chat Completions user messages whose
// string content contains uploaded image attachments into multimodal content arrays:
// [{"type":"text","text":...}, {"type":"image_url","image_url":{"url":"data:..."}}]
func injectOpenAIChatImages(raw []byte) ([]byte, bool) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, false
	}
	msgs, ok := payload["messages"].([]any)
	if !ok {
		return nil, false
	}
	budget := int64(maxTotalInlineImageBytes)
	changed := false
	for _, item := range msgs {
		m, ok := item.(map[string]any)
		if !ok || m["role"] != "user" {
			continue
		}
		text, ok := m["content"].(string)
		if !ok {
			continue
		}
		paths := extractAttachmentImagePaths(text)
		imgs := loadInlineImages(paths, &budget)
		if len(imgs) == 0 {
			continue
		}
		parts := make([]any, 0, 1+len(imgs))
		parts = append(parts, map[string]any{"type": "text", "text": text})
		for _, img := range imgs {
			parts = append(parts, map[string]any{
				"type": "image_url",
				"image_url": map[string]any{
					"url": fmt.Sprintf("data:%s;base64,%s", img.MimeType, img.Base64),
				},
			})
		}
		m["content"] = parts
		changed = true
	}
	if !changed {
		return nil, false
	}
	out, err := json.Marshal(payload)
	if err != nil {
		return nil, false
	}
	return out, true
}

// injectOpenAIResponsesImages upgrades OpenAI Responses API user input items
// containing uploaded image attachments to include input_image blocks.
func injectOpenAIResponsesImages(raw []byte) ([]byte, bool) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, false
	}
	items, ok := payload["input"].([]any)
	if !ok {
		return nil, false
	}
	budget := int64(maxTotalInlineImageBytes)
	changed := false
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok || m["role"] != "user" {
			continue
		}
		switch c := m["content"].(type) {
		case string:
			paths := extractAttachmentImagePaths(c)
			imgs := loadInlineImages(paths, &budget)
			if len(imgs) == 0 {
				continue
			}
			parts := make([]any, 0, 1+len(imgs))
			parts = append(parts, map[string]any{"type": "input_text", "text": c})
			for _, img := range imgs {
				parts = append(parts, map[string]any{
					"type":      "input_image",
					"image_url": fmt.Sprintf("data:%s;base64,%s", img.MimeType, img.Base64),
				})
			}
			m["content"] = parts
			changed = true
		case []any:
			var added []any
			for _, block := range c {
				bm, ok := block.(map[string]any)
				if !ok {
					continue
				}
				text, _ := bm["text"].(string)
				imgs := loadInlineImages(extractAttachmentImagePaths(text), &budget)
				for _, img := range imgs {
					added = append(added, map[string]any{
						"type":      "input_image",
						"image_url": fmt.Sprintf("data:%s;base64,%s", img.MimeType, img.Base64),
					})
				}
			}
			if len(added) > 0 {
				m["content"] = append(c, added...)
				changed = true
			}
		}
	}
	if !changed {
		return nil, false
	}
	out, err := json.Marshal(payload)
	if err != nil {
		return nil, false
	}
	return out, true
}

// injectAnthropicImages appends Anthropic base64 image blocks to user messages
// whose text blocks reference uploaded image attachments.
func injectAnthropicImages(raw []byte) ([]byte, bool) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, false
	}
	msgs, ok := payload["messages"].([]any)
	if !ok {
		return nil, false
	}
	budget := int64(maxTotalInlineImageBytes)
	changed := false
	for _, item := range msgs {
		m, ok := item.(map[string]any)
		if !ok || m["role"] != "user" {
			continue
		}
		blocks, ok := m["content"].([]any)
		if !ok {
			continue
		}
		var newBlocks []any
		msgChanged := false
		for _, block := range blocks {
			newBlocks = append(newBlocks, block)
			bm, ok := block.(map[string]any)
			if !ok || bm["type"] != "text" {
				continue
			}
			text, _ := bm["text"].(string)
			imgs := loadInlineImages(extractAttachmentImagePaths(text), &budget)
			for _, img := range imgs {
				newBlocks = append(newBlocks, map[string]any{
					"type": "image",
					"source": map[string]any{
						"type":       "base64",
						"media_type": img.MimeType,
						"data":       img.Base64,
					},
				})
				msgChanged = true
			}
		}
		if msgChanged {
			m["content"] = newBlocks
			changed = true
		}
	}
	if !changed {
		return nil, false
	}
	out, err := json.Marshal(payload)
	if err != nil {
		return nil, false
	}
	return out, true
}
