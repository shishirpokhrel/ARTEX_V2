package agent

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

// 1x1 red PNG
const testPNG1x1Base64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

func writeTestUploadImage(t *testing.T, name string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "sessions", "conv-1", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(testPNG1x1Base64)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestInjectOpenAIChatImages(t *testing.T) {
	imgPath := writeTestUploadImage(t, "shot.png")
	msg := "What is in this screenshot?\n\n[User-Uploaded Attachments] (absolute paths; inspect with Read/Bash if needed):\n- " + imgPath + " (70 B)"
	body, _ := json.Marshal(map[string]any{
		"model": "qwen3.8-27B",
		"messages": []map[string]any{
			{"role": "system", "content": "You are helpful."},
			{"role": "user", "content": msg},
		},
	})
	req, _ := http.NewRequest(http.MethodPost, "https://example.com/v1/chat/completions", bytes.NewReader(body))
	injectMultimodalImages(req, llm.FormatOpenAI)

	var out struct {
		Messages []struct {
			Role    string `json:"role"`
			Content any    `json:"content"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(req.Body).Decode(&out); err != nil {
		t.Fatalf("decode updated body: %v", err)
	}
	parts, ok := out.Messages[1].Content.([]any)
	if !ok || len(parts) != 2 {
		t.Fatalf("expected 2 content parts, got %#v", out.Messages[1].Content)
	}
	imgPart := parts[1].(map[string]any)
	if imgPart["type"] != "image_url" {
		t.Fatalf("expected image_url part, got %#v", imgPart)
	}
	urlObj := imgPart["image_url"].(map[string]any)
	urlStr, _ := urlObj["url"].(string)
	if !strings.HasPrefix(urlStr, "data:image/png;base64,") {
		t.Fatalf("unexpected image_url: %q", urlStr)
	}
}

func TestInjectAnthropicImages(t *testing.T) {
	imgPath := writeTestUploadImage(t, "shot.png")
	msg := "Describe\n\n[User-Uploaded Attachments] (absolute paths; inspect with Read/Bash if needed):\n- " + imgPath + " (70 B)"
	body, _ := json.Marshal(map[string]any{
		"model": "claude-opus-4-8",
		"messages": []map[string]any{
			{"role": "user", "content": []map[string]any{{"type": "text", "text": msg}}},
		},
	})
	req, _ := http.NewRequest(http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	injectMultimodalImages(req, llm.FormatAnthropic)

	var out struct {
		Messages []struct {
			Content []map[string]any `json:"content"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(req.Body).Decode(&out); err != nil {
		t.Fatalf("decode updated body: %v", err)
	}
	if len(out.Messages[0].Content) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(out.Messages[0].Content))
	}
	imgBlock := out.Messages[0].Content[1]
	if imgBlock["type"] != "image" {
		t.Fatalf("expected image block, got %#v", imgBlock)
	}
	src := imgBlock["source"].(map[string]any)
	if src["media_type"] != "image/png" || src["type"] != "base64" {
		t.Fatalf("unexpected source: %#v", src)
	}
}

func TestExtractAttachmentImagePathsIgnoresOutsideUploads(t *testing.T) {
	// Even if a file exists outside an "uploads" directory, it must be ignored.
	p := filepath.Join(t.TempDir(), "secret.png")
	raw, _ := base64.StdEncoding.DecodeString(testPNG1x1Base64)
	_ = os.WriteFile(p, raw, 0o644)

	text := "check\n\n[User-Uploaded Attachments] (absolute paths; inspect with Read/Bash if needed):\n- " + p + " (70 B)"
	if got := extractAttachmentImagePaths(text); len(got) != 0 {
		t.Fatalf("expected non-uploads path to be ignored, got %v", got)
	}
}
