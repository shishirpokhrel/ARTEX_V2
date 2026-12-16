---
name: rest-api-audit
description: "Audit REST API security: schema validation, mass assignment, error hygiene, and version lifecycle."
license: MIT
compatibility: ARTEX agents
---

# REST API Security Audit

Evaluate RESTful HTTP APIs against OpenAPI specifications and OWASP API Security best practices to ensure strict input validation, safe serialization, and clean lifecycle governance.

## Core Review Areas

- **Contract & Schema Validation**:
  - Verify strict request validation (types, formats, enums, min/max lengths, array bounds) and rejection of unknown/extra JSON fields (`DisallowUnknownFields` / strict schema mode) to block mass assignment.
  - Check `Content-Type` enforcement (`application/json` required on JSON endpoints) and `Accept` header handling.
- **Response & Error Hygiene**:
  - Use explicit response DTOs rather than serializing raw database ORM models (prevents accidental exposure of password hashes, tokens, or internal flags).
  - Return safe, consistent RFC 7807 Problem Details without stack traces, SQL errors, internal IPs, or framework versions.
- **HTTP Semantics & Methods**:
  - Enforce explicit allowed methods per route (`405 Method Not Allowed` without leaking internal handler info).
  - Check `X-HTTP-Method-Override` or framework method tunneling if unused (disable it).
- **Pagination, Filtering & Sorting**:
  - Cap `limit`/`page_size` strictly, validate sort/filter field names against explicit allowlists, and prevent expensive wildcard queries.
- **API Inventory & Deprecation**:
  - Identify undocumented/shadow endpoints, exposed Swagger/OpenAPI UIs in production (require auth if internal), and unmaintained legacy versions (`/v1/`).

## Deliverable Format

- **Endpoint Review Table**: `Route | Method | AuthZ | Input/DTO Binding | Error Hygiene | Issues & Fix`.
