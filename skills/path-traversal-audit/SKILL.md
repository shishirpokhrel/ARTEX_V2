---
name: path-traversal-audit
description: "Audit filesystem operations, path canonicalization, archive extraction, and static file serving."
license: MIT
compatibility: ARTEX agents
---

# Path Traversal & Filesystem Safety Audit

Review every code path that constructs filesystem paths from external input, database records, or archive entries to prevent arbitrary file read, overwrite, or deletion outside intended directories.

## Core Review Areas

- **Canonicalization & Containment**:
  - Verify paths are cleaned and resolved to canonical absolute paths (including resolving symlinks via `filepath.EvalSymlinks` / `realpath`) and confirmed to stay within an allowed base directory using separator-safe prefix checks (`base + sep` or `filepath.Rel` / `os.Root`).
  - Beware sibling-prefix bugs (e.g., `/app/data-secret` matching `strings.HasPrefix(p, "/app/data")`).
- **Archive Extraction (Zip-Slip / Tar-Slip)**:
  - Verify every archive entry rejects absolute paths, `..` traversal segments, drive letters, and symlinks/hardlinks pointing outside the extraction root.
- **Static File Servers & Proxies**:
  - Check web server alias/rewrite rules (e.g., Nginx `location /static` without trailing slash paired with `alias /var/www/static/`), directory listing exposure, and hidden dotfile exposure (`.git`, `.env`).
- **Prefer IDs over Paths**:
  - Replace client-supplied file paths with opaque database IDs mapped to server-controlled paths.

## Audit Workflow

1. Search for filesystem read/write/delete/open/archive calls across the codebase.
2. Trace whether any path component derives from URL params, query strings, headers, JSON fields, or archive headers.
3. Verify canonical containment and symlink handling for each dynamic path.

## Deliverable Format

- **Filesystem Sink Table**: `File:Line | Operation | Input Source | Containment Check | Symlink Safe | Verdict`.
- **Safe Helper Pattern**: Idiomatic containment function and edge-case unit tests (`../`, sibling prefix, symlink).
