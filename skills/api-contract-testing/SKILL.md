---
name: api-contract-testing
description: "Design API contract and schema regression tests: OpenAPI/Protobuf compatibility, Pact, and CI gates."
license: MIT
compatibility: ARTEX agents
---

# API Contract & Compatibility Testing

Prevent breaking changes across microservices, frontend clients, and partner integrations through automated schema validation, consumer-driven contracts, and backwards-compatibility CI gates.

## Core Review & Testing Areas

- **Schema & Spec Parity**:
  - Verify live API requests/responses match OpenAPI 3.x / JSON Schema / GraphQL SDL / Protobuf specs (status codes, content types, required fields, nullable semantics, enum values, error envelopes).
- **Backwards-Compatibility Rules**:
  - Flag breaking changes automatically in CI: removing/renaming fields, tightening input validation, changing field types/formats, altering HTTP status codes, removing enum variants, or reusing Protobuf field numbers.
  - Enforce additive-only evolution + explicit deprecation windows before removal.
- **Consumer-Driven Contract Testing (CDCT)**:
  - Capture real consumer expectations (Pact / contract fixtures) and verify providers against all active consumer contracts in CI—catching integration drift without slow brittle full-stack E2E environments.
- **Boundary & Negative Contract Cases**:
  - Test malformed JSON, missing required fields, wrong `Content-Type`, unknown fields, pagination edges (`limit=0`, max limit, invalid cursor), idempotency key replay, and auth/rate-limit error schemas (`401`/`403`/`422`/`429`).

## Deliverable Format

- **Contract Coverage Matrix**: `Endpoint/Topic | Spec Source | Consumers | Compat Gate | Missing Negative Cases`.
- **CI Contract Check Blueprint**: Exact schema-diff and contract-verification steps for PR pipelines.
