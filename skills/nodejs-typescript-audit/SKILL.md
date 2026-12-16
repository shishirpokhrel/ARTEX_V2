---
name: nodejs-typescript-audit
description: "Audit Node.js, Express, and Next.js apps: prototype pollution, SSR/RSC boundaries, and npm safety."
license: MIT
compatibility: ARTEX agents
---

# Node.js & TypeScript Security Audit

Evaluate Node.js backends, Express/Fastify APIs, and Next.js/SSR applications for JavaScript-specific vulnerability classes, server/client boundary leaks, and package security.

## Core Review Areas

- **Prototype Pollution & Object Safety**:
  - Audit recursive object merge/clone/set helpers (`lodash.merge`, custom deep-assign, `obj[k1][k2] = val`) to ensure `__proto__`, `constructor`, and `prototype` keys are blocked or `Object.create(null)` / `Map` is used.
- **Next.js / SSR / Server Actions Boundaries**:
  - Verify server-only secrets (`process.env.*` without `NEXT_PUBLIC_`) never cross into client components or serialized props.
  - Verify every Next.js Server Action and API route explicitly enforces authentication, authorization, and Zod/schema validation (never rely solely on middleware for auth).
  - Audit `dangerouslySetInnerHTML`, SSR HTML serialization (`</script>` escaping), and open redirect handling in `redirect()` / middleware.
- **Injection, Child Processes & Paths**:
  - Flag `child_process.exec`/`execSync` (prefer `execFile` with argv array), `eval`/`new Function`/`vm` (Node `vm` is not a security sandbox), raw SQL/NoSQL operator injection, and `path.join` without canonical containment checks.
- **Express/HTTP Hardening**:
  - Verify `helmet` security headers, explicit `express.json({ limit })`, strict `trust proxy` depth, `HttpOnly`/`Secure`/`SameSite` cookies, and safe error middleware.
- **Runtime & npm Hygiene**:
  - Check lockfile integrity (`npm ci`), ReDoS-prone regexes on event loop, and updated Node LTS version.

## Deliverable Format

- **Node/TS Audit Findings**: `File:Line | Layer (API/SSR/Deps) | Issue | Severity | Concrete TS/JS Patch`.
