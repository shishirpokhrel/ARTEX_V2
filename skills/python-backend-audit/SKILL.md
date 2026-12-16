---
name: python-backend-audit
description: "Audit Python backends (FastAPI, Django, Flask): ORM safety, Jinja2, YAML/pickle, and ASGI/WSGI."
license: MIT
compatibility: ARTEX agents
---

# Python Backend Security Audit

Review Python web services (FastAPI, Django, Flask, Celery workers) for framework security misconfigurations, unsafe deserialization, injection risks, and dependency hygiene.

## Core Review Areas

- **Framework & Config Hygiene**:
  - Confirm `DEBUG=False` in production (Django/Flask), strong rotated `SECRET_KEY` from secret manager, strict `ALLOWED_HOSTS`, and secure proxy header handling (`ProxyFix` / `SECURE_PROXY_SSL_HEADER` trusted hops only).
  - Review FastAPI dependency-injection (`Depends`) auth coverage across routers and Pydantic strict schema validation (reject/ignore unexpected fields to prevent mass assignment).
- **Database & Templates**:
  - Audit raw SQL (`cursor.execute`, SQLAlchemy `text()`, Django `.raw()`/`.extra()`) for f-string/`%`/`.format()` interpolation; enforce bound parameters.
  - Verify Jinja2/Django autoescaping is enabled; audit `|safe`, `Markup()`, and never build template strings dynamically from user input (`Template(user_input)`).
- **Serialization & Subprocess Safety**:
  - Flag `pickle`, `marshal`, `shelve`, `yaml.load()` (must use `yaml.safe_load()`), `eval()`, `exec()`, and `subprocess.*(..., shell=True)` on untrusted input.
  - Replace `xml.etree`/`minidom` on untrusted XML with `defusedxml`.
- **Files, Requests & Async**:
  - Verify safe path joining (`Path.resolve()` containment check), `requests`/`httpx` explicit `timeout` and `verify=True`, and SSRF IP validation on outbound calls.

## Deliverable Format

- **Python Audit Table**: `File:Line | Framework/API | Issue | Risk | Idiomatic Python Fix`.
