---
name: business-logic
description: Verify Business Logic weaknesses in authorized workflows by checking state transitions and documented invariants.
---

# Verify Business Logic

## When to use

Use for in-scope order, discount, reward, quota, approval, or account workflows where valid requests might violate a business rule. Obtain the intended rule first. If the rule is unknown, report an open question rather than asserting a vulnerability.

## Verification workflow

1. Map the actor, resource, states, allowed transitions, and invariant for one workflow, such as refunds not exceeding settled payments or a single-use reward remaining single-use.
2. Complete the normal flow with sandbox or test-owned resources. Capture server-side state and ledger entries before and after the action.
3. Change one condition per trial: skip, repeat, or reorder a step; modify an input after validation; or use a small number of concurrent requests to test idempotency. Stay within approved amounts and resource limits.
4. Query the final server-side state, including asynchronous processing where applicable. Compare equivalent Web, API, and worker paths only if they are in scope.

## Confirmation and false positives

Confirm with an explicit intended rule and a repeatable, persistent state that violates it. A UI-only discrepancy or transient response is insufficient. Check for documented promotions, administrator privileges, asynchronous settlement, eventual consistency, and environment-specific rules with the product owner.

## Report and stop

Report initial state, actor, action sequence, expected invariant, observed persistent state, impact, and the smallest reproducible test. Redact account and transaction details. Stop if testing would cause real payments, asset transfers, inventory disruption, or effects on other users; use an isolated simulation instead.

## References

- [OWASP WSTG v4.2: Business Logic Testing](https://wstg.owasp.org/v4.2/4-Web_Application_Security_Testing/10-Business_Logic_Testing/)
