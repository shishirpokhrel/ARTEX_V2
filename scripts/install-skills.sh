#!/usr/bin/env bash
# Install ARTEX V2 security, cloud, API & read-only CVE verification skills (SKILL.md)
# into an existing ARTEX installation or any SKILL.md-compatible AI agent
# (Claude Code, Codex, OpenCode, Antigravity).
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/shishirpokhrel/ARTEX_V2/main/scripts/install-skills.sh | bash
#   ./scripts/install-skills.sh --dest ~/.claude/skills
#   ./scripts/install-skills.sh --only cve --dest ./skills
#   ./scripts/install-skills.sh --only security --dest ~/.agents/skills

set -euo pipefail

REPO_URL="${ARTEX_V2_REPO:-https://github.com/shishirpokhrel/ARTEX_V2.git}"
BRANCH="${ARTEX_V2_BRANCH:-main}"
DEST="./skills"
ONLY="all"
FORCE=0

usage() {
  cat <<'EOF'
ARTEX V2 Skills Installer (228 SKILL.md security & CVE playbooks)

Options:
  -d, --dest <dir>       Destination skills directory (default: ./skills)
                         Examples: ./skills, ~/.claude/skills, ~/.agents/skills
  -o, --only <set>       Skill subset to install: all | cve | security (default: all)
  -f, --force            Overwrite existing skill directories with the same name
  -h, --help             Show this help message
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -d|--dest)
      DEST="$2"
      shift 2
      ;;
    -o|--only)
      ONLY="$2"
      shift 2
      ;;
    -f|--force)
      FORCE=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

case "$ONLY" in
  all|cve|security) ;;
  *)
    echo "Invalid --only value: '$ONLY' (expected: all, cve, or security)" >&2
    exit 1
    ;;
esac

# Expand leading tilde if passed literally
DEST="${DEST/#\~/$HOME}"

if ! command -v git >/dev/null 2>&1; then
  echo "Error: git is required to install skills." >&2
  exit 1
fi

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

echo "Fetching ARTEX V2 skills (${ONLY}) from ${REPO_URL} (${BRANCH})..."
git clone --depth 1 --filter=blob:none --sparse --branch "$BRANCH" "$REPO_URL" "$TMP_DIR/repo" >/dev/null 2>&1
git -C "$TMP_DIR/repo" sparse-checkout set skills >/dev/null 2>&1

mkdir -p "$DEST"

installed=0
skipped=0

for skill_dir in "$TMP_DIR/repo/skills"/*/; do
  [[ -d "$skill_dir" ]] || continue
  skill_name="$(basename "$skill_dir")"

  if [[ "$ONLY" == "cve" && "$skill_name" != check-cve-* ]]; then
    continue
  fi
  if [[ "$ONLY" == "security" && "$skill_name" == check-cve-* ]]; then
    continue
  fi

  target="${DEST}/${skill_name}"
  if [[ -e "$target" && "$FORCE" -ne 1 ]]; then
    skipped=$((skipped + 1))
    continue
  fi

  rm -rf "$target"
  cp -R "$skill_dir" "$target"
  installed=$((installed + 1))
done

echo "Done: installed ${installed} skill(s) into ${DEST} (skipped ${skipped} existing; pass --force to overwrite)."
