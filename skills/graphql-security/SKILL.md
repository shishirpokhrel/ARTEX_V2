---
name: graphql-security
description: "Verify GraphQL resolver authorization and query-cost controls with bounded requests."
---

# Verify GraphQL Security

## When to use

Use when an in-scope API exposes GraphQL operations. This skill tests resolver-specific authorization and query controls; use the general IDOR/BFLA skills for proven object or function authorization defects.

## Low-impact workflow

1. Review the approved schema, resolver ownership, role policy, and documented limits for depth, complexity, aliases, batching, and pagination.
2. Use two assessment-owned accounts and one harmless object to compare a normal field query and mutation authorization. Change one field or role at a time; do not enumerate the schema beyond approved introspection.
3. Review cost-limit and timeout configuration. In staging only, use a short bounded query at the documented limit to verify rejection; do not run nested, recursive, or batched load probes.
4. Correlate denied operations with resolver logs so a gateway-level 200 with GraphQL errors is not mistaken for success.

## Confirmation and false positives

Confirm a defect when a lower-privilege test role receives a restricted field, performs a restricted mutation, or a bounded staging check demonstrates a documented cost control is ineffective. Introspection availability, HTTP 200 with an error payload, and theoretical query complexity alone are insufficient findings.

## Report and stop

Report the operation and field, expected role or cost policy, minimal request, response or log evidence, and affected resolver. Stop after one proof. Do not use deep recursion, high-cost aliases, or production load tests.

## References

- [OWASP GraphQL Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/GraphQL_Cheat_Sheet.html)
