---
name: idor
description: "Verify IDOR/BOLA (insecure direct object reference) within an authorized scope using owned accounts and test objects."
---

# Verify IDOR / BOLA

## When to use

Use this skill when an object ID, file key, tenant ID, or GraphQL node ID may let one user act on another user's resource. Evaluate the subject, object, and action together. A guessable ID or HTTP 200 alone is not a finding.

## Low-impact workflow

1. Confirm the authorized scope and expected access rule. Use two approved, unrelated test accounts A and B. Have A create an object containing a harmless unique marker.
2. Record A's normal access to that object and B's normal access to B's own object. Replay B's request with only the object reference changed to A's test object. The reference may be in a path, query, body, or GraphQL argument.
3. Prefer a read-only check. If write access must be tested, make one reversible change to the test object and verify the final state from A's account. Do not enumerate IDs or touch other users' data.

## Confirmation and false positives

Confirm only when B receives A's nonpublic test content or causes a persistent, unauthorized change to A's test object. Preserve redacted requests, responses, roles, ownership, and before/after state. Rule out intentionally public or shared objects, delegated access, accounts mapped to the same identity, cache artifacts, empty responses, and generic success pages.

## Report and stop

Report the affected object and action, expected access, observed access, minimal reproduction, evidence location, and impact. Mark uncertain cases as unconfirmed. Stop after one sufficient proof or when the next step would involve out-of-scope objects, irreversible actions, or real sensitive data.

## References

- [OWASP API1:2023 Broken Object Level Authorization](https://api-security.owasp.org/editions/2023/en/0xa1-broken-object-level-authorization/)
