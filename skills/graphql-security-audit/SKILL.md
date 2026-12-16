---
name: graphql-security-audit
description: "Audit GraphQL APIs: resolver authorization, query depth/cost limits, batching, and introspection."
license: MIT
compatibility: ARTEX agents
---

# GraphQL Security Audit

Review GraphQL schemas, resolvers, execution middleware, and subscriptions for authorization gaps, resource exhaustion vectors, and information disclosure.

## Core Review Areas

- **Resolver & Field-Level Authorization**:
  - Verify authorization is enforced in the business/domain layer or on *every* root query, mutation, subscription, and sensitive nested field resolver—not only at top-level entry queries (prevents reaching restricted objects via alternate graph edges).
  - Verify mutations enforce the same tenant and role invariants as queries.
- **Query Complexity & Resource Controls**:
  - Enforce maximum query depth, static/dynamic query cost limits, pagination limits on list connections, and execution timeouts.
  - Bound or disable query batching (array queries) and excessive field aliasing to prevent brute-force amplification (e.g., OTP/login mutations) and CPU/DB exhaustion.
  - Prefer **Persisted Queries / Allowlisted Operations** for first-party apps in production.
- **Schema Exposure & Error Hygiene**:
  - Disable introspection and GraphQL Playground/GraphiQL in production (unless intentionally public API).
  - Disable field-suggestion hints (`Did you mean ...?`) in production errors if schema secrecy is desired, and strip internal stack traces.
- **Input & Directive Safety**:
  - Validate custom scalars, input lengths, and directive counts; guard against CSRF on cookie-authenticated GraphQL endpoints (require JSON `Content-Type` + CSRF defense; disallow mutations over `GET`).

## Deliverable Format

- **GraphQL Control Checklist**: `Control | Current Config | Risk | Recommended Middleware/Schema Fix`.
