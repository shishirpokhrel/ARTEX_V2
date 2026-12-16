// Package selfupdate implements ARTEX's one-click web UI update: pulling a new binary
// from GitHub Releases, verifying and staging it, and atomically swapping it on next startup.
//
// Overall division of labor (see start.sh / start.bat):
//
//	Startup script = simple supervisor loop that only decides whether to relaunch based on exit code
//	This package   = all error-prone logic (download / SHA256 verify / smoke test / swap / rollback)
//
// Swapping lives in Go rather than scripts because SHA256 verification and smoke testing
// would have to be duplicated across sh and bat (sha256sum / shasum / certutil), and this
// is the step that must never fail—swapping in an unrunnable binary causes the supervisor
// to relaunch it endlessly, forcing manual recovery on the machine.
//
// A full upgrade spans three process startups:
//
//	1. Old server receives /api/update/apply -> downloads & verifies -> stages artex.new -> exit 75
//	2. Script relaunches old version -> Bootstrap finds artex.new -> verifies + smoke tests -> swaps -> exit 75
//	3. Script relaunches, now running new version -> Bootstrap logs an attempt -> clears marker after stable startup
//
// Failure at any step reverts to the old version: if step 2 fails verification, the staged
// file is deleted and the old version keeps running; if step 3 crashes before clearing the
// marker 3 times in a row, artex.old is automatically restored.
package selfupdate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ExitRestart is the exit code (EX_TEMPFAIL) telling the supervisor script to relaunch
// the process immediately without crash backoff. 0 means normal stop (script exits loop);
// any other code is treated as a crash.
const ExitRestart = 75

// maxAttempts is the number of startup attempts allowed after swapping. Each startup
// of the new version increments the counter; surviving settleDelay clears the marker;
// crashing maxAttempts times in a row indicates the new version cannot start and triggers rollback.
const maxAttempts = 3

// Paths holds all files involved in an upgrade, anchored under the **executable's directory**.
// Deliberately avoids CWD: when run as a service, the working directory may be / or an
// arbitrary path, which would put staged files in the wrong place and break the swap logic.
type Paths struct {
	Dir     string // Directory containing the executable
	Current string // Currently running binary        artex      / artex.exe
	New     string // Staged new version              artex.new  / artex.new.exe
	Sum     string // New version SHA256 (hex)        artex.new.sha256 / artex.new.exe.sha256
	Old     string // Old version backup before swap  artex.old  / artex.old.exe
	Marker  string // Upgrade state marker            artex.upgrade.json
}

// ResolvePaths derives all upgrade paths from the current executable.
//
// On Windows, .new and .old must also carry the .exe suffix, otherwise the smoke test
// and post-swap execution will fail; therefore we strip the extension before appending
// the suffix so naming stays symmetric across platforms.
func ResolvePaths() (Paths, error) {
	exe, err := os.Executable()
	if err != nil {
		return Paths{}, fmt.Errorf("locate executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	dir := filepath.Dir(exe)
	name := filepath.Base(exe)
	ext := filepath.Ext(name) // ".exe" on Windows, usually empty on Unix
	stem := strings.TrimSuffix(name, ext)

	join := func(suffix string) string { return filepath.Join(dir, stem+suffix+ext) }
	return Paths{
		Dir:     dir,
		Current: exe,
		New:     join(".new"),
		Sum:     join(".new") + ".sha256",
		Old:     join(".old"),
		Marker:  filepath.Join(dir, stem+".upgrade.json"),
	}, nil
}

// marker records the progress of a swap so automatic rollback can trigger if the new version fails to start.
type marker struct {
	From     string `json:"from"`     // Version before upgrade
	To       string `json:"to"`       // Target version
	Attempts int    `json:"attempts"` // Startup attempts since swap
	StagedAt int64  `json:"staged_at"`
}

func readMarker(path string) (marker, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return marker{}, false
	}
	var m marker
	if json.Unmarshal(b, &m) != nil {
		return marker{}, false
	}
	return m, true
}

func writeMarker(path string, m marker) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// cleanStaged removes staged artifacts. Called on swap success, verification failure,
// or user cancellation so a leftover artex.new is not retried on the next startup.
func cleanStaged(p Paths) {
	_ = os.Remove(p.New)
	_ = os.Remove(p.Sum)
}

// CompareVersions compares two version strings, returning -1/0/1 (a<b / a==b / a>b).
// ok=false indicates at least one side is not a comparable version (e.g. a local dev build
// like "dev" or "0.3.7-2-gabc1234-dirty" from git describe), in which case callers should
// disable one-click updates so an in-progress dev build is not overwritten by a release.
func CompareVersions(a, b string) (int, bool) {
	av, aok := parseVersion(a)
	bv, bok := parseVersion(b)
	if !aok || !bok {
		return 0, false
	}
	for i := range 3 {
		if av[i] != bv[i] {
			if av[i] < bv[i] {
				return -1, true
			}
			return 1, true
		}
	}
	return 0, true
}

// parseVersion parses a version string like "v0.3.7" or "0.3.7" into [3]int.
//
// Only accepts clean three-part versions: non-tag builds in build.sh use git describe
// to emit suffixed versions such as "0.3.7-2-gabc1234", which must be treated as
// non-comparable rather than 0.3.7—otherwise dev builds would falsely appear "up to date"
// or be overwritten by a formal release.
func parseVersion(s string) ([3]int, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return [3]int{}, false
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// InDocker reports whether the process is running inside a container. Under Docker,
// swapping writes to the container's writable layer, so `docker compose up -d` recreating
// the container reverts to the image's bundled version—this is expected (at that point
// the user is already pulling a new image), and the frontend should explain this clearly.
func InDocker() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	b, err := os.ReadFile("/proc/1/cgroup")
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "docker") || strings.Contains(s, "containerd")
}
