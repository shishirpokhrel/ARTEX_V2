---
name: frontend-spa-audit
description: "Audit frontend/SPA security: token storage, DOM sinks, third-party SRI, postMessage, and bundles."
license: MIT
compatibility: ARTEX agents
---

# Frontend & SPA Security Audit

Review Single-Page Applications (React, Vue, Angular, Svelte) and browser integrations for client-side vulnerabilities, secret exposure, and cross-origin messaging flaws.

## Core Review Areas

- **Sensitive Data & Token Handling**:
  - Audit authentication token storage (`localStorage`/`sessionStorage` exposed to XSS vs. `HttpOnly`/`Secure`/`SameSite` cookies or BFF pattern).
  - Inspect built JS bundles and environment variables (`VITE_*`, `NEXT_PUBLIC_*`, `REACT_APP_*`) to confirm zero private API keys, admin credentials, or internal secrets are shipped to browsers.
  - Verify production builds do not publicly expose unauthenticated `.js.map` source maps if proprietary/internal routes should remain private.
- **DOM & Rendering Sinks**:
  - Audit raw HTML injection escapes (`dangerouslySetInnerHTML`, `v-html`, `bypassSecurityTrust*`), dynamic `href`/`src` attributes (validate `https:`/`http:`/`mailto:` schemes), and client-side routers for open redirects.
- **Cross-Origin Messaging & Iframes**:
  - Verify every `window.addEventListener("message", ...)` strictly checks `event.origin === EXPECTED_ORIGIN` before trusting data, and every `postMessage(data, targetOrigin)` specifies an exact `targetOrigin` (never `"*"` for sensitive data).
  - Audit embedded `<iframe>` elements for `sandbox` attributes and `rel="noopener noreferrer"` on external `target="_blank"` links.
- **Third-Party Scripts & Supply Chain**:
  - Require Subresource Integrity (`integrity="sha384-..."` + `crossorigin="anonymous"`) for third-party CDN scripts/styles and restrict script origins via CSP.

## Deliverable Format

- **Frontend Security Checklist**: `Component/File | Surface | Risk | Concrete Code/Header Fix`.
