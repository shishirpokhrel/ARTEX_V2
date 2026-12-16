package agent

import (
	"log"
	"path/filepath"

	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/noaadapter"
)

// noaWarn returns a diagnostics sink tagging non-fatal noa messages with the
// session, routed through the package logger (agents have no per-instance one).
func noaWarn(session string) func(string) {
	return func(msg string) { log.Printf("[noa] %s: %s", session, msg) }
}

// noa is the "model-driven context compaction" mechanism introduced in norma v0.4.0,
// exposed as an experimental platform feature toggled by users in System Settings.
// It is mutually exclusive with built-in compaction: noaadapter.Enable is the single
// entry point that wires the Compactor, Compress tool, and three resident prompt
// sections at once; not calling Enable leaves it off (built-in compaction works as
// usual). The toggle is resolved per run via each agent's noaEnabledFn, so switching
// only affects subsequent runs without rebuilding the agent.

// enableNoa wires noa into opts when the resolver reports it enabled. archiveRoot is
// the persistent base directory for compacted originals (using the global workDir so
// all agents land under <workDir>/noa rather than scattered across task/intent dirs);
// sessionID names the archive subdirectory beneath it (globally unique so there are
// no collisions within the same base directory).
//
// noa is experimental: setup failure must never abort a real task. Errors are
// reported via onWarn and execution falls back to built-in compaction. When enabled
// successfully, opts.Compaction is cleared so agentcore does not warn about having
// two context managers configured at once.
func enableNoa(opts *agentcore.Options, enabled func() bool, archiveRoot, sessionID string, onWarn func(string)) {
	if enabled == nil || !enabled() {
		return
	}
	if opts.OnWarn == nil {
		opts.OnWarn = onWarn
	}
	if err := noaadapter.Enable(opts, noaadapter.Options{
		ArchiveBaseDir: filepath.Join(archiveRoot, "noa"),
		SessionID:      sessionID,
		OnWarn:         onWarn,
	}); err != nil {
		if onWarn != nil {
			onWarn("failed to enable noa compaction, falling back to built-in compaction: " + err.Error())
		}
		return
	}
	// Compactor overrides Compaction, but agentcore warns every time both are set; clear it explicitly.
	opts.Compaction = nil
}
