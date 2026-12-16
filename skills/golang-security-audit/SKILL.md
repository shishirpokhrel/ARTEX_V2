---
name: golang-security-audit
description: "Audit Go services: SQL bindings, html/template, path/zip containment, TLS config, and concurrency."
license: MIT
compatibility: ARTEX agents
---

# Go Security Audit

Review Go backend services, CLIs, and network proxies for memory/concurrency safety, injection defenses, filesystem containment, and cryptographic/TLS correctness.

## Core Review Areas

- **SQL, Templates & Commands**:
  - Verify `database/sql` / `pgx` queries use positional placeholders (`$1`, `?`), never `fmt.Sprintf` with user input (strict allowlist for dynamic column/sort names).
  - Verify HTML rendering uses `html/template` (never `text/template` for HTML); audit all `template.HTML`/`template.JS`/`template.URL` casts.
  - Verify `os/exec.Command` avoids `sh -c` interpolation and uses explicit argv slices.
- **Filesystem & Archive Containment**:
  - Audit `filepath.Join` + `filepath.Clean` on untrusted names (use `os.Root` in Go 1.24+ or canonical `filepath.Rel` / symlink-evaluated base prefix checks with trailing separator).
  - Audit `archive/zip` and `archive/tar` extraction for traversal entries, symlinks, and uncompressed size bombs (`io.LimitReader`).
- **HTTP, TLS & Cryptography**:
  - Flag `tls.Config{InsecureSkipVerify: true}`, TLS < 1.2, `math/rand` used for tokens/secrets (must use `crypto/rand`), and `==` instead of `subtle.ConstantTimeCompare` on MACs/tokens.
  - Verify `http.Server` sets `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, and handlers bound bodies with `http.MaxBytesReader`.
  - Verify outbound `http.Client` sets explicit timeouts and SSRF-safe `DialContext` when fetching user-supplied URLs.
- **Concurrency & Resource Safety**:
  - Check for data races (`go test -race`), goroutine leaks, missing `defer resp.Body.Close()`, and unbounded slice/map allocations driven by untrusted sizes.

## Deliverable Format

- **Go Audit Table**: `File:Line | Category | Issue | Severity | Idiomatic Go Fix`.
