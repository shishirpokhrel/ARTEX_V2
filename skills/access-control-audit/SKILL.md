---
name: access-control-audit
description: "Audit RBAC/ABAC authorization, object-level and function-level checks, and multi-tenant isolation."
license: MIT
compatibility: ARTEX agents
---

# Access Control Audit

Assess authorization enforcement across every API route, UI action, background job, and data query to prevent horizontal, vertical, and cross-tenant privilege violations.

## Core Review Areas

- **Deny by Default**: Confirm every route requires explicit authentication and authorization policy unless intentionally public; avoid scattered ad-hoc checks inside handlers.
- **Object-Level Authorization (BOLA/IDOR)**: Verify that data queries scope records by authenticated subject and tenant (`WHERE id = $1 AND tenant_id = $2`), not by client-supplied `user_id`/`org_id` alone.
- **Function-Level Authorization (BFLA)**: Verify admin, support, internal, and state-changing routes enforce role/permission checks on all HTTP methods (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`).
- **Multi-Tenant Isolation**: Check database queries, caches (tenant-prefixed keys), object storage paths, search indexes, and async job queues for cross-tenant leakage.
- **Indirect References & Exports**: Audit bulk endpoints, CSV/PDF exports, webhooks, GraphQL nested resolvers, and presigned download links for authorization parity.

## Audit Workflow

1. Build a **Role x Endpoint x Action** matrix covering Unauthenticated, Standard User, Tenant B User, and Admin roles.
2. Trace authorization middleware and repository queries from router registration down to the data layer.
3. Verify permission changes (role downgrade, org removal, account disable) take effect immediately rather than waiting for long-lived token expiry.

## Remediation Patterns

- Centralize policy enforcement (middleware, policy engine, or PostgreSQL Row-Level Security).
- Derive actor and tenant identity exclusively from verified server-side session/token claims.
- Add automated negative authorization tests for every sensitive endpoint (assert `403` for cross-tenant and lower-privilege callers).
