#!/usr/bin/env bash
# ARTEX Update Script: 1) Docker update (pull new image & recreate)  2) Local build update (rebuild binary)
# Counterpart to install.sh: install handles initial setup, update upgrades to a new version.
# No manual DB migration needed - artex idempotently re-runs schema.sql on every startup
# (including ADD COLUMN/CREATE INDEX IF NOT EXISTS), so "restart = migrate". Data (pgdata volume, ./data, ./skills) is unaffected.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info(){ printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok(){   printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn(){ printf '\033[33m[!]\033[0m %s\n' "$*"; }
die(){  printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }
ask(){  local p="$1" d="${2:-}" a; read -rp "$p${d:+ [$d]}: " a; echo "${a:-$d}"; }

# ── Optional: Sync repo to latest code (updates compose/scripts/local build source) ──
sync_repo(){
  [ -d .git ] && command -v git >/dev/null 2>&1 || { warn "Not a git working copy, skipping git pull"; return; }
  [ "$(ask 'Pull latest code (git pull --ff-only)? (y/n)' y)" = y ] || return
  if ! git pull --ff-only; then
    warn "git pull could not fast-forward (local changes or diverged branches) - please resolve manually and retry; continuing with current code"
  fi
}

# ── 1) Docker Update ──────────────────────────────
update_docker(){
  command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1 \
    || die "docker / docker compose not detected; please install and deploy using ./install.sh first"
  [ -f .env ] || die ".env not found; please run ./install.sh first to complete initial deployment"

  # Optional: Upgrade to a specified version tag (leave blank to keep ARTEX_TAG from .env, default latest)
  local tag; tag="$(ask 'Target image tag (Enter to keep .env / latest)' '')"
  if [ -n "$tag" ]; then
    if grep -q '^ARTEX_TAG=' .env; then
      sed -i.bak "s|^ARTEX_TAG=.*|ARTEX_TAG=${tag}|" .env && rm -f .env.bak
    else
      printf '\nARTEX_TAG=%s\n' "$tag" >> .env
    fi
    ok "Set ARTEX_TAG to ${tag}"
  fi

  # Only touch artex: postgres is pinned to 16-alpine and does not need upgrading alongside it
  # (pulling it wastes bandwidth and major version changes carry compatibility risks). artex declares
  # depends_on postgres, so bringing up the service starts pg automatically if down and leaves it untouched if running.
  info "Pulling new image (artex only)..."
  docker compose pull artex
  info "Recreating and starting (artex auto-migrates schema on restart)..."
  docker compose up -d artex
  ok "Update complete -> http://localhost:8787"
  info "View logs: docker compose logs -f artex"
  info "Clean up old images (optional): docker image prune -f"
}

# ── 2) Local Build Update ─────────────────────────
update_local(){
  command -v go >/dev/null 2>&1 || die "Go (>=1.26) not detected: https://go.dev/dl/"
  [ -f config.json ] || warn "config.json not found - for initial deployment please use ./install.sh instead"
  ok "Go: $(go version)"

  if command -v npm >/dev/null 2>&1; then
    info "Rebuilding frontend static artifacts..."
    ( cd web && npm ci && npm run build:static )
    rm -rf server/webui/dist && cp -r web/out server/webui/dist
    info "Recompiling single binary with embedded UI..."
    CGO_ENABLED=0 go build -tags embedui -trimpath -o artex ./cmd/artex
  else
    warn "npm not detected: building backend **without embedded frontend** (run npm run dev separately for frontend)"
    CGO_ENABLED=0 go build -o artex ./cmd/artex
  fi
  ok "Build complete -> ./artex"
  warn "Please restart the running artex process for changes to take effect (schema auto-migrates on restart)"
}

echo "=============================="
echo "  ARTEX Update"
echo "  1) Docker update (pull new image & recreate)"
echo "  2) Local update (rebuild with go)"
echo "=============================="
case "$(ask 'Choice' 1)" in
  1) sync_repo; update_docker ;;
  2) sync_repo; update_local ;;
  *) die "Invalid choice" ;;
esac