package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testPNG1x1 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="

func TestChatUploadAndServeImage(t *testing.T) {
	s := &Server{m: &Manager{dir: t.TempDir()}}

	pngBytes, err := base64.StdEncoding.DecodeString(testPNG1x1)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "screenshot.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(pngBytes)
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/chat/upload?scope=session&id=conv-42", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	s.chatUpload(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload status=%d body=%s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Attachments []chatAttachment `json:"attachments"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Attachments) != 1 {
		t.Fatalf("expected 1 attachment, got %d", len(resp.Attachments))
	}
	att := resp.Attachments[0]
	if att.ContentType != "image/png" {
		t.Fatalf("expected image/png, got %q", att.ContentType)
	}
	if att.URL != "/api/chat/upload?scope=session&id=conv-42&name=screenshot.png" {
		t.Fatalf("unexpected url: %q", att.URL)
	}

	// Serve it back
	getReq := httptest.NewRequest(http.MethodGet, att.URL, nil)
	getRec := httptest.NewRecorder()
	s.chatUploadServe(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("serve status=%d body=%s", getRec.Code, getRec.Body.String())
	}
	if got := getRec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("expected Content-Type image/png, got %q", got)
	}
	if !bytes.Equal(getRec.Body.Bytes(), pngBytes) {
		t.Fatalf("served bytes mismatch")
	}

	// Reject path traversal
	badReq := httptest.NewRequest(http.MethodGet, "/api/chat/upload?scope=session&id=conv-42&name=../secret.txt", nil)
	badRec := httptest.NewRecorder()
	s.chatUploadServe(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for traversal, got %d", badRec.Code)
	}
}
