#!/bin/sh
# ARTEX Watchdog Startup Script (Linux / macOS / Docker ENTRYPOINT)
#
# Usage:
#   ./start.sh                           Run in foreground (Ctrl-C to stop)
#   nohup ./start.sh >artex.log 2>&1 &   Run in background
#   ./start.sh -addr :9000               Additional flags are passed through to artex as-is
#
# It does one thing only: launch artex, and decide whether to restart it based on its exit code.
#
#   0      Normal user stop          -> exit loop
#   75     Restart requested by app  -> restart immediately ("One-Click Update" or "Rollback" clicked in UI)
#   Other  Crash                     -> restart after backoff (1->2->4... up to 60s)
#
# Download, SHA256 verification, and binary replacement are intentionally NOT done here:
# those would have to be maintained twice in sh and bat, and they are the most error-prone
# step - if replaced with an unrunnable binary, this script would faithfully restart it in a
# loop until manual recovery on the machine. All verification and replacement stay in Go
# (selfupdate package), handled by artex itself on startup, keeping the script simple.
set -u

cd "$(dirname "$0")" || exit 1

BIN=./artex
[ -x "$BIN" ] || { echo "[artex] Executable not found: $BIN" >&2; exit 1; }

RESTART_CODE=75
MAX_DELAY=60

child=0
stopping=0

# Forward stop signals to the artex process.
#
# Required under Docker: docker stop only sends SIGTERM to PID 1 (this script), not to
# child processes. Without forwarding, artex never receives the signal for graceful shutdown
# and gets force-killed by SIGKILL after 10s, cutting off running tasks mid-flight.
forward() {
	stopping=1
	if [ "$child" -ne 0 ]; then
		kill -TERM "$child" 2>/dev/null || true
	fi
}
trap forward INT TERM

delay=1
while :; do
	"$BIN" "$@" &
	child=$!

	# A signal interrupts wait and makes it return >128. Meanwhile the child is still shutting down
	# gracefully, so we must wait once more to obtain its real exit code.
	wait "$child"
	code=$?
	if [ "$code" -gt 128 ]; then
		wait "$child"
		code=$?
	fi
	child=0

	if [ "$stopping" -eq 1 ]; then
		echo "[artex] Stopped"
		exit 0
	fi

	case "$code" in
		0)
			echo "[artex] Exited normally"
			exit 0
			;;
		"$RESTART_CODE")
			# Update/rollback ready: artex will apply the new binary on startup (see selfupdate.Bootstrap).
			echo "[artex] Restart requested (applying new version)..."
			delay=1
			;;
		*)
			echo "[artex] Exited abnormally (code=$code), restarting in ${delay}s" >&2
			sleep "$delay"
			delay=$((delay * 2))
			[ "$delay" -gt "$MAX_DELAY" ] && delay=$MAX_DELAY
			;;
	esac
done