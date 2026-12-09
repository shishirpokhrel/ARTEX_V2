package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoginRateLimiter(t *testing.T) {
	l := newLoginRateLimiter()
	base := time.Now()
	ip := "192.0.2.10"

	for i := 0; i < loginMaxFailures; i++ {
		if !l.allow(ip, base.Add(time.Duration(i)*time.Second)) {
			t.Fatalf("expected attempt %d to be allowed", i)
		}
		l.recordFailure(ip, base.Add(time.Duration(i)*time.Second))
	}
	if l.allow(ip, base.Add(time.Minute)) {
		t.Fatal("expected IP to be rate-limited after max failures")
	}
	// Different IP should still be allowed.
	if !l.allow("192.0.2.11", base.Add(time.Minute)) {
		t.Fatal("expected different IP to be allowed")
	}
	// After the window expires, the IP should be allowed again.
	if !l.allow(ip, base.Add(loginWindow+time.Minute)) {
		t.Fatal("expected IP to be allowed after rate-limit window expires")
	}
	// Reset clears failures immediately.
	l.recordFailure(ip, base)
	l.reset(ip)
	if !l.allow(ip, base) {
		t.Fatal("expected IP to be allowed after reset")
	}
}

func TestRotateJWTKeyRevokesOldTokens(t *testing.T) {
	keyDir := t.TempDir()
	key, err := loadOrCreateJWTKey(keyDir, keyDir)
	if err != nil {
		t.Fatalf("loadOrCreateJWTKey: %v", err)
	}
	s := &Server{jwtKey: key, jwtKeyDir: keyDir}
	oldTok, err := signJWT(s.currentJWTKey())
	if err != nil {
		t.Fatalf("signJWT: %v", err)
	}
	if !verifyJWT(oldTok, s.currentJWTKey()) {
		t.Fatal("expected old token to verify before rotation")
	}
	if err := s.rotateJWTKey(); err != nil {
		t.Fatalf("rotateJWTKey: %v", err)
	}
	if verifyJWT(oldTok, s.currentJWTKey()) {
		t.Fatal("expected old token to be invalid after rotation")
	}
	newTok, err := signJWT(s.currentJWTKey())
	if err != nil {
		t.Fatalf("signJWT after rotation: %v", err)
	}
	if !verifyJWT(newTok, s.currentJWTKey()) {
		t.Fatal("expected new token to verify after rotation")
	}
}

func TestWorkspaceResolveBlocksSymlinkEscape(t *testing.T) {
	wsDir := t.TempDir()
	outsideDir := t.TempDir()
	secret := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(secret, []byte("top-secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(wsDir, "escape")
	if err := os.Symlink(outsideDir, linkPath); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	s := &Server{m: &Manager{dir: wsDir}}
	if _, ok := s.wsResolve("escape"); ok {
		t.Fatal("expected symlink directory escaping workspace to be rejected")
	}
	if _, ok := s.wsResolve("escape/secret.txt"); ok {
		t.Fatal("expected file through escaping symlink to be rejected")
	}
	if _, ok := s.wsResolve("escape/newfile.txt"); ok {
		t.Fatal("expected non-existent file through escaping symlink to be rejected")
	}
	if _, ok := s.wsResolve("normal/sub/file.txt"); !ok {
		t.Fatal("expected normal path inside workspace to be allowed")
	}
}
