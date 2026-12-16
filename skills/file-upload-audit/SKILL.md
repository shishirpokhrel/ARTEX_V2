---
name: file-upload-audit
description: "Audit file upload handling, type/content validation, archive safety, and isolated object storage."
license: MIT
compatibility: ARTEX agents
---

# File Upload Security Audit

Evaluate file ingestion, processing, storage, and serving pipelines to prevent stored XSS, path traversal, parser vulnerabilities, resource exhaustion, and server-side code execution.

## Core Review Areas

- **Type & Content Validation**:
  - Never trust `Content-Type` headers or client extensions alone. Enforce an explicit extension allowlist, verify magic bytes/file structure, and re-encode images/media where feasible (strips embedded scripts/EXIF metadata).
- **Filename & Path Hygiene**:
  - Discard user-supplied filenames for storage keys; generate random UUIDs/hashes and store original display names purely as escaped metadata.
- **Storage & Serving Isolation**:
  - Store uploads outside the web root in object storage (S3/GCS/Blob) with private ACLs.
  - Serve user uploads from a separate sandbox domain (not the app's primary origin) with `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, and restrictive CSP.
- **Resource & Archive Safety**:
  - Enforce strict max file size, request timeout, and per-user quotas.
  - For ZIP/TAR/Office/XML archives: guard against zip bombs (max uncompressed size & file count), zip-slip (`../` entry paths), and symlinks.
- **Downstream Processing**:
  - Run antivirus/malware scanning, PDF/image conversion, or document parsing in isolated, low-privilege sandboxes with tight memory/CPU/time limits.

## Deliverable Format

- **Upload Pipeline Checklist**: `Upload Endpoint | Allowed Types | Validation | Storage/Domain Isolation | Size/Archive Limits | Gaps`.
- **Remediation Plan**: Concrete validation code, storage headers, and sandbox configuration.
