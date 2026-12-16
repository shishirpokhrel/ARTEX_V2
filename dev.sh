#!/usr/bin/env bash
# Dev mode: run backend (:8787) + traffic proxy (:8788) alongside frontend next dev (:5173).
# Frontend proxies /api to backend; Ctrl-C exits all processes together.
#
# For single-binary (embedded frontend) mode, see the "Single Binary" section in README instead of this script.
set -euo pipefail
cd "$(dirname "$0")"

# Terminate all child processes in this process group (backend + frontend) on exit.
cleanup() { kill 0 2>/dev/null || true; }
trap cleanup EXIT INT TERM

# Backend (standard go run, without embedded frontend); concurrent work agent count is configured in "System Settings".
go run ./cmd/artex -addr :8787 -proxy 127.0.0.1:8788 &

# Frontend hot reload (Vite/Next dev server, proxying /api to :8787).
( cd web && npm run dev ) &

echo "[dev] Backend :8787 / Proxy :8788 / Frontend http://localhost:5173  (Ctrl-C to exit)"
wait
