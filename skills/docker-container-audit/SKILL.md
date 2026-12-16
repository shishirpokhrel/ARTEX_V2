---
name: docker-container-audit
description: "Audit Dockerfiles, container images, runtime privileges, secret layers, and registry trust."
license: MIT
compatibility: ARTEX agents
---

# Docker & Container Security Audit

Evaluate Dockerfiles, compose configurations, built images, and container runtime settings to minimize attack surface and prevent container breakout or secret leakage.

## Core Review Areas

- **Dockerfile & Build Hygiene**:
  - Use multi-stage builds and minimal runtime bases (`distroless`, `scratch`, or slim images) pinned by immutable `@sha256:` digest.
  - Never embed secrets via `ENV`, `ARG`, or `COPY` into image layers (use BuildKit `--mount=type=secret`); verify `.dockerignore` excludes `.git`, `.env`, keys, and local data.
  - Run as an explicit non-root `USER` with non-zero UID/GID; avoid installing compilers/shells/debug packages in final production stages.
- **Runtime & Compose Hardening**:
  - Flag `--privileged`, mounted `/var/run/docker.sock`, `network_mode: host`, `pid: host`, and unnecessary Linux capabilities (`cap_drop: [ALL]`, add back only minimal required caps).
  - Prefer `read_only: true` root filesystem with scoped `tmpfs` mounts, `no-new-privileges: true`, and explicit memory/CPU/PID limits.
- **Image Integrity & Scanning**:
  - Verify automated CVE scanning in CI, SBOM attachment, private registry authentication, and image signing (Cosign/Notary).

## Deliverable Format

- **Container Hardening Table**: `File/Service | Issue | Impact | Concrete Dockerfile / Compose Diff`.
