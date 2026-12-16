package selfupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"time"
)

// smokeEnv causes child processes launched by the smoke test to skip Bootstrap directly.
//
// Strictly speaking, omitting it wouldn't break anything: the child process's
// os.Executable() is artex.new, so all derived paths have the .new prefix and
// won't touch the real upgrade files. However, relying on that coincidence is fragile;
// an explicit short-circuit is clear and saves the child process an unnecessary disk probe.
const smokeEnv = "ARTEX_SELFUPDATE_SMOKE"

// Action is the directive returned by Bootstrap to main.
type Action int

const (
	// Continue: start the server as normal.
	Continue Action = iota
	// Restart: exit immediately with ExitRestart so the supervisor script relaunches the process.
	Restart
)

// State describes the upgrade state at this startup, allowing /api/update/check
// to report accurately to the frontend whether the previous upgrade succeeded or rolled back.
type State struct {
	Pending     bool   // Swapped to new binary, awaiting stability confirmation
	RolledBack  bool   // Automatic rollback was just performed on this startup
	FailedStage bool   // Staged artifact failed verification/smoke test and was discarded
	Detail      string // Single-sentence user-facing explanation
}

// Bootstrap runs at the very beginning of main and must be called before
// listening on any ports or opening the database.
//
// Three scenarios:
//
//	1. Staged artifact artex.new exists -> verify + smoke test; if passed, swap and request restart; if failed, discard and keep running old version
//	2. Only marker file remains         -> just swapped; increment attempt counter; roll back after exceeding max failed attempts
//	3. Nothing present                  -> normal startup
func Bootstrap() (Action, State) {
	if os.Getenv(smokeEnv) != "" {
		return Continue, State{}
	}
	p, err := ResolvePaths()
	if err != nil {
		log.Printf("[update] skipping bootstrap: %v", err)
		return Continue, State{}
	}

	if _, err := os.Stat(p.New); err == nil {
		return applyStaged(p)
	}

	m, ok := readMarker(p.Marker)
	if !ok {
		return Continue, State{}
	}
	return confirmOrRollback(p, m)
}

// applyStaged handles the "staged artifact exists" case: swap if verification passes, discard if it fails.
//
// This is the only place in the entire upgrade pipeline that overwrites the executable,
// and it is the final gate—the smoke test catches corrupted downloads, wrong architectures,
// and missing dynamic libraries. Allowing an unrunnable binary through would cause the
// supervisor script to restart it endlessly without Go code ever running, making automatic
// rollback impossible.
func applyStaged(p Paths) (Action, State) {
	m, _ := readMarker(p.Marker)

	if err := verifyStaged(p); err != nil {
		log.Printf("[update] staged new version failed verification and was discarded; continuing with current version: %v", err)
		cleanStaged(p)
		_ = os.Remove(p.Marker)
		return Continue, State{FailedStage: true, Detail: "New version verification failed and was discarded: " + err.Error()}
	}

	if err := swap(p); err != nil {
		log.Printf("[update] binary swap failed; continuing with current version: %v", err)
		cleanStaged(p)
		_ = os.Remove(p.Marker)
		return Continue, State{FailedStage: true, Detail: "Swap failed: " + err.Error()}
	}

	// Swap succeeded. Keep the marker so the next startup (running the new version) can confirm stability.
	m.Attempts = 0
	if m.StagedAt == 0 {
		m.StagedAt = time.Now().Unix()
	}
	if err := writeMarker(p.Marker, m); err != nil {
		log.Printf("[update] failed to write upgrade marker (automatic rollback disabled): %v", err)
	}
	log.Printf("[update] swapped to %s, exiting to restart (exit %d)", orUnknown(m.To), ExitRestart)
	return Restart, State{Pending: true}
}

// confirmOrRollback handles post-swap startups: increments attempt count and restores
// the previous version if the limit is exceeded.
//
// The counter only increments once Go code executes, so it covers failures where the
// binary can exec but crashes during initialization (incompatible config, port in use,
// broken DB migration). "Cannot exec at all" is caught before the swap by the smoke
// test; together they provide full coverage.
func confirmOrRollback(p Paths, m marker) (Action, State) {
	m.Attempts++
	if m.Attempts > maxAttempts {
		if err := rollback(p); err != nil {
			// Even rollback failed; do not restart again or we'll loop forever. Remove the marker
			// and let the process try to start as-is so the user can at least see the reason in logs.
			log.Printf("[update] new version failed to start %d times in a row, and rollback failed: %v", maxAttempts, err)
			_ = os.Remove(p.Marker)
			return Continue, State{Detail: "New version failed to start and rollback failed: " + err.Error()}
		}
		log.Printf("[update] new version failed to start %d times in a row; rolled back to %s, exiting to restart (exit %d)",
			maxAttempts, orUnknown(m.From), ExitRestart)
		_ = os.Remove(p.Marker)
		return Restart, State{RolledBack: true, Detail: fmt.Sprintf("New version failed to start; rolled back to %s", orUnknown(m.From))}
	}
	if err := writeMarker(p.Marker, m); err != nil {
		log.Printf("[update] failed to update upgrade marker: %v", err)
	}
	log.Printf("[update] starting new version (attempt %d/%d); upgrade will be confirmed after stable runtime",
		m.Attempts, maxAttempts)
	return Continue, State{Pending: true}
}

// Settle confirms the new version is running stably and removes the upgrade marker.
//
// Called by main after a delay once the HTTP server is listening: only surviving this
// duration counts; otherwise the marker remains and subsequent restarts continue
// incrementing Attempts until rollback triggers.
func Settle() {
	p, err := ResolvePaths()
	if err != nil {
		return
	}
	settle(p)
}

func settle(p Paths) {
	if _, ok := readMarker(p.Marker); !ok {
		return // not a post-upgrade startup; nothing to do
	}
	if err := os.Remove(p.Marker); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("[update] failed to clear upgrade marker: %v", err)
		return
	}
	log.Printf("[update] new version is running stably; upgrade complete (previous version kept as %s)", p.Old)
}

// SettleDelay is the uptime required before considering the new version stable.
const SettleDelay = 30 * time.Second

// verifyStaged verifies the staged artifact: first checks SHA256, then actually launches it once.
func verifyStaged(p Paths) error {
	want, err := os.ReadFile(p.Sum)
	if err != nil {
		return fmt.Errorf("read checksum: %w", err)
	}
	got, err := fileSHA256(p.New)
	if err != nil {
		return fmt.Errorf("compute checksum: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(string(want)), got) {
		return errors.New("SHA256 mismatch (corrupted download or tampered file)")
	}
	return smokeTest(p.New)
}

// smokeTest launches the new binary with -h to verify it can actually execute on this system.
// This catches truncated downloads, wrong architecture (exec format error), missing dependencies, etc.
func smokeTest(bin string) error {
	if err := os.Chmod(bin, 0o755); err != nil {
		return fmt.Errorf("grant execute permission: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, bin, "-h")
	cmd.Env = append(os.Environ(), smokeEnv+"=1")
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return errors.New("smoke test timed out (new binary unresponsive)")
	}
	if err != nil {
		snippet := strings.TrimSpace(string(out))
		if len(snippet) > 300 {
			snippet = snippet[:300] + "..."
		}
		return fmt.Errorf("smoke test failed: %v: %s", err, snippet)
	}
	return nil
}

// swap replaces the current binary with the staged new version.
//
// Both Unix and Windows allow renaming a running executable (Windows forbids deleting
// or overwriting it, not renaming), so no platform branching or self-shutdown is needed here.
func swap(p Paths) error {
	// Windows rename does not overwrite an existing target, so .old from a previous upgrade must be removed first.
	if err := os.Remove(p.Old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("clean old backup %s: %w", p.Old, err)
	}
	if err := os.Rename(p.Current, p.Old); err != nil {
		return fmt.Errorf("back up current version: %w", err)
	}
	if err := os.Rename(p.New, p.Current); err != nil {
		// Swap failed after moving the current binary away; restore it immediately so next startup still has an executable.
		if rerr := os.Rename(p.Old, p.Current); rerr != nil {
			return fmt.Errorf("install new version failed (%v), and restore current version failed: %w", err, rerr)
		}
		return fmt.Errorf("install new version: %w", err)
	}
	_ = os.Remove(p.Sum)
	return nil
}

// rollback restores the old version backed up by swap.
func rollback(p Paths) error {
	if _, err := os.Stat(p.Old); err != nil {
		return fmt.Errorf("no backup available for rollback at %s: %w", p.Old, err)
	}
	// Move the unbootable new version to .failed for debugging instead of deleting it outright.
	failed := p.Current + ".failed"
	_ = os.Remove(failed)
	if err := os.Rename(p.Current, failed); err != nil {
		return fmt.Errorf("move failed version aside: %w", err)
	}
	if err := os.Rename(p.Old, p.Current); err != nil {
		return fmt.Errorf("restore old version: %w", err)
	}
	return nil
}

// Rollback implements /api/update/rollback: manually reverts to the previous version.
// It only swaps binaries; restarting is still handled by the supervisor script (caller exits with ExitRestart).
func Rollback() error {
	p, err := ResolvePaths()
	if err != nil {
		return err
	}
	if _, err := os.Stat(p.Old); err != nil {
		return errors.New("no previous version available for rollback (" + p.Old + " does not exist)")
	}
	cleanStaged(p)
	if err := smokeTest(p.Old); err != nil {
		return fmt.Errorf("previous version cannot execute; refusing rollback: %w", err)
	}
	// Swap current and backup so a rollback can itself be rolled back if needed.
	tmp := p.Current + ".swap"
	_ = os.Remove(tmp)
	if err := os.Rename(p.Current, tmp); err != nil {
		return fmt.Errorf("move current version aside: %w", err)
	}
	if err := os.Rename(p.Old, p.Current); err != nil {
		_ = os.Rename(tmp, p.Current)
		return fmt.Errorf("install previous version: %w", err)
	}
	if err := os.Rename(tmp, p.Old); err != nil {
		log.Printf("[update] failed to rotate backup after rollback (non-fatal): %v", err)
	}
	_ = os.Remove(p.Marker)
	return nil
}

// HasBackup reports whether a previous version exists for rollback, so the frontend
// knows whether to display the rollback button.
func HasBackup() bool {
	p, err := ResolvePaths()
	if err != nil {
		return false
	}
	_, err = os.Stat(p.Old)
	return err == nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func orUnknown(s string) string {
	if strings.TrimSpace(s) == "" {
		return "unknown version"
	}
	return s
}
