---
name: xss-csp-audit
description: "Review XSS defenses, context-aware output encoding, DOM sinks, sanitization, and CSP policies."
license: MIT
compatibility: ARTEX agents
---

# XSS & CSP Security Audit

Evaluate client-side and server-side rendering paths to eliminate Cross-Site Scripting (Stored, Reflected, and DOM-based) and strengthen browser defense-in-depth with Content Security Policy.

## Core Review Areas

- **Server-Side Templates**: Confirm auto-escaping is enabled by default; audit every raw/unescaped escape hatch (`dangerouslySetInnerHTML`, `v-html`, `[innerHTML]`, `|safe`, `template.HTML`, `{!! !!}`).
- **DOM Sinks & URLs**: Audit `innerHTML`, `outerHTML`, `document.write`, `insertAdjacentHTML`, `eval`/`Function`, and dynamic `href`/`src` attributes (`javascript:` and `data:` scheme rejection).
- **Rich Text / Markdown / SVG**: Verify untrusted HTML/Markdown is sanitized with a maintained allowlist sanitizer (e.g., DOMPurify) configured safely; serve user-uploaded SVG/HTML from an isolated sandbox domain with `Content-Disposition: attachment`.
- **Content-Security-Policy (CSP)**: Check for missing CSP, `unsafe-inline`, `unsafe-eval`, wildcard hosts (`*`, `https:`), or missing `object-src 'none'` and `base-uri 'self'`. Prefer nonce- or hash-based `strict-dynamic` policies.
- **Cookie & Session Isolation**: Verify session cookies use `HttpOnly` to limit script-based token theft if an XSS flaw occurs.

## Audit Workflow

1. Search codebase for unsafe rendering APIs, manual HTML concatenation, and URL redirect/link bindings.
2. Inspect HTTP response headers (`Content-Security-Policy`, `Content-Type`, `X-Content-Type-Options: nosniff`).
3. Verify JSON API responses never render with `text/html` content types.

## Deliverable Format

- **Unsafe Sink Inventory**: `Location | Context (HTML/Attr/JS/URL) | Data Origin | Risk | Safe Replacement`.
- **Recommended CSP Header**: Tight, deployable policy (with `Content-Security-Policy-Report-Only` rollout plan).
