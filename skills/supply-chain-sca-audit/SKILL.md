---
name: supply-chain-sca-audit
description: "Audit third-party dependencies, lockfiles, SBOMs, CVE reachability, and typosquatting controls."
license: MIT
compatibility: ARTEX agents
---

# Software Supply Chain & SCA Audit

Assess open-source dependencies, package registries, build scripts, and SBOM hygiene to prioritize reachable vulnerabilities and reduce supply-chain compromise risk.

## Core Review Areas

- **Lockfile & Integrity Enforcement**:
  - Verify lockfiles (`go.sum`, `package-lock.json`, `pnpm-lock.yaml`, `uv.lock`, `Cargo.lock`) are committed and installs use frozen/integrity-checked modes (`npm ci`, `go mod verify`).
  - Check registry configs (`.npmrc`, `pip.conf`, `GOPROXY`) to prevent dependency confusion (scope private packages explicitly; never fall back to public registries for internal package names).
- **Vulnerability Triage & Reachability**:
  - Distinguish reachable, exploitable CVEs in production runtime paths from dev-only, test-only, or unreachable library functions.
  - Flag unmaintained/EOL frameworks, deprecated crypto packages, and unnecessary high-privilege dependencies.
- **Install Scripts & Typosquatting**:
  - Review npm/pip lifecycle hooks (`postinstall`, `setup.py`) and verify `--ignore-scripts` or strict allowlists in CI where practical.
  - Audit newly added package names, maintainer provenance, and repository links.
- **SBOM & Governance**:
  - Verify CycloneDX/SPDX SBOM generation per release, automated update PR cadence (Renovate/Dependabot), and license compliance.

## Deliverable Format

- **Dependency Risk Matrix**: `Package | Version | Ecosystem | CVE/Risk | Reachable? | Upgrade/Mitigation Plan`.
